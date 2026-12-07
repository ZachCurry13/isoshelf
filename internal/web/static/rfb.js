"use strict";

// A small viewer for a virtual computer's screen (VNC, "RFB" 3.8), for Test
// boot on a server. It speaks the least that works: no password (the screen
// is only reachable through isoshelf, behind its own sign-in), raw pixels,
// and the keyboard and mouse. No library: that is all of it.

const KEYSYMS = {
  Backspace: 0xff08, Tab: 0xff09, Enter: 0xff0d, Escape: 0xff1b, Insert: 0xff63, Delete: 0xffff,
  Home: 0xff50, End: 0xff57, PageUp: 0xff55, PageDown: 0xff56,
  ArrowLeft: 0xff51, ArrowUp: 0xff52, ArrowRight: 0xff53, ArrowDown: 0xff54,
  Shift: 0xffe1, Control: 0xffe3, Alt: 0xffe9, Meta: 0xffe7, CapsLock: 0xffe5,
};
for (let i = 1; i <= 12; i++) KEYSYMS[`F${i}`] = 0xffbe + i - 1;

// keysym is the number VNC uses for a key: its own for a letter or symbol,
// a table's for the rest. 0 means a key with no meaning to a computer.
function keysym(e) {
  const base = KEYSYMS[e.key];
  if (base) return e.location === 2 && e.key !== "Enter" ? base + 1 : base;
  if (e.key.length === 0 || [...e.key].length !== 1) return 0;
  const cp = e.key.codePointAt(0);
  return cp < 0x100 ? cp : 0x01000000 + cp;
}

class Viewer {
  // canvas is drawn on; url is the WebSocket; say is told what is going on.
  constructor(canvas, url, say) {
    this.canvas = canvas;
    this.ctx = canvas.getContext("2d");
    this.url = url;
    this.say = say;
    this.chunks = [];
    this.have = 0;
    this.waiter = null;
    this.down = new Map(); // key code -> keysym, so a release matches its press
    this.buttons = 0;
    this.handshaken = false;
    this.stopped = false;
  }

  // run connects and draws until the screen goes away. It rejects before the
  // handshake finished if the screen wasn't ready, so the caller can try again.
  async run() {
    const ws = (this.ws = new WebSocket(this.url));
    ws.binaryType = "arraybuffer";
    const opened = new Promise((resolve, reject) => {
      ws.onopen = resolve;
      ws.onerror = () => reject(new Error("couldn't connect"));
    });
    ws.onmessage = (e) => this.push(new Uint8Array(e.data));
    ws.onclose = () => { this.closed = true; this.wake(); };
    await opened;
    await this.handshake();
    this.handshaken = true;
    if (this.say) // One message that doesn't change on a touch: text that grew when the
    // screen was tapped would move it out from under the finger.
    this.say("Tap or click the screen to use it. On a phone, Keyboard types into it.");
    this.listen();
    await this.updates();
  }

  stop() {
    this.stopped = true;
    this.unlisten && this.unlisten();
    if (this.ws) this.ws.close();
  }

  push(bytes) { this.chunks.push(bytes); this.have += bytes.length; this.wake(); }
  wake() { if (this.waiter) { const w = this.waiter; this.waiter = null; w(); } }

  // read waits for n bytes.
  async read(n) {
    while (this.have < n) {
      if (this.closed) throw new Error("the screen closed");
      await new Promise((resolve) => { this.waiter = resolve; });
    }
    const out = new Uint8Array(n);
    let at = 0;
    while (at < n) {
      const head = this.chunks[0];
      const take = Math.min(head.length, n - at);
      out.set(head.subarray(0, take), at);
      at += take;
      if (take === head.length) this.chunks.shift(); else this.chunks[0] = head.subarray(take);
    }
    this.have -= n;
    return out;
  }

  send(bytes) { if (this.ws.readyState === 1) this.ws.send(bytes instanceof Uint8Array ? bytes : new Uint8Array(bytes)); }

  async handshake() {
    await this.read(12); // the server's version
    this.send(new TextEncoder().encode("RFB 003.008\n"));
    const count = (await this.read(1))[0];
    if (count === 0) throw new Error("the screen refused the connection");
    const types = await this.read(count);
    if (!types.includes(1)) throw new Error("the screen wants a password isoshelf doesn't have");
    this.send([1]);
    const result = new DataView((await this.read(4)).buffer).getUint32(0);
    if (result !== 0) throw new Error("the screen refused the connection");
    this.send([1]); // other viewers may stay
    const init = new DataView((await this.read(24)).buffer);
    this.resize(init.getUint16(0), init.getUint16(2));
    await this.read(init.getUint32(20)); // its name
    // 32 bits a pixel, blue first: what putImageData wants, once the unused
    // byte is made opaque.
    this.send([0, 0, 0, 0, 32, 24, 0, 1, 0, 255, 0, 255, 0, 255, 16, 8, 0, 0, 0, 0]);
    // Raw pixels, and being told when the screen changes size.
    this.send([2, 0, 0, 2, 0, 0, 0, 0, 0xff, 0xff, 0xff, 0x21]);
    this.ask(false);
  }

  resize(w, h) {
    this.w = w;
    this.h = h;
    this.canvas.width = w;
    this.canvas.height = h;
  }

  ask(incremental) {
    const m = new DataView(new ArrayBuffer(10));
    m.setUint8(0, 3);
    m.setUint8(1, incremental ? 1 : 0);
    m.setUint16(6, this.w);
    m.setUint16(8, this.h);
    this.send(new Uint8Array(m.buffer));
  }

  async updates() {
    for (;;) {
      const type = (await this.read(1))[0];
      if (type === 0) {
        const head = new DataView((await this.read(3)).buffer);
        const rects = head.getUint16(1);
        for (let i = 0; i < rects; i++) await this.rect();
        this.ask(true);
      } else if (type === 1) {
        const m = new DataView((await this.read(5)).buffer);
        await this.read(m.getUint16(3) * 6);
      } else if (type === 3) {
        const m = new DataView((await this.read(7)).buffer);
        await this.read(m.getUint32(3));
      } else if (type !== 2) {
        throw new Error("the screen sent something unexpected");
      }
    }
  }

  async rect() {
    const r = new DataView((await this.read(12)).buffer);
    const x = r.getUint16(0), y = r.getUint16(2), w = r.getUint16(4), h = r.getUint16(6), enc = r.getInt32(8);
    if (enc === 0) {
      const src = await this.read(w * h * 4);
      const image = this.ctx.createImageData(w, h);
      const dst = image.data;
      for (let i = 0; i < src.length; i += 4) {
        dst[i] = src[i + 2];
        dst[i + 1] = src[i + 1];
        dst[i + 2] = src[i];
        dst[i + 3] = 255;
      }
      this.ctx.putImageData(image, x, y);
    } else if (enc === -223) {
      this.resize(w, h);
      this.ask(false);
    } else {
      throw new Error("the screen used a drawing method isoshelf doesn't know");
    }
  }

  // ---- keyboard and mouse ----

  key(sym, down) {
    const m = new DataView(new ArrayBuffer(8));
    m.setUint8(0, 4);
    m.setUint8(1, down ? 1 : 0);
    m.setUint32(4, sym);
    this.send(new Uint8Array(m.buffer));
  }

  pointer(e, wheel) {
    // The picture is fitted inside the canvas's box keeping its shape, so
    // there may be bands beside or above it; the position is read from where
    // the picture actually is.
    const box = this.canvas.getBoundingClientRect();
    const scale = Math.min(box.width / this.w, box.height / this.h) || 1;
    const left = box.left + (box.width - this.w * scale) / 2;
    const top = box.top + (box.height - this.h * scale) / 2;
    const x = Math.max(0, Math.min(this.w - 1, Math.round((e.clientX - left) / scale)));
    const y = Math.max(0, Math.min(this.h - 1, Math.round((e.clientY - top) / scale)));
    const send = (mask) => {
      const m = new DataView(new ArrayBuffer(6));
      m.setUint8(0, 5);
      m.setUint8(1, mask);
      m.setUint16(2, x);
      m.setUint16(4, y);
      this.send(new Uint8Array(m.buffer));
    };
    if (wheel) {
      const bit = wheel < 0 ? 8 : 16; // buttons 4 and 5 are the wheel
      send(this.buttons | bit);
      send(this.buttons);
    } else {
      send(this.buttons);
    }
  }

  // bit is the mask for a mouse button: left, middle and right are 1, 2 and 4
  // in VNC and 0, 1 and 2 in the browser, so it is a shift.
  bit(e) { return e.button <= 2 ? 1 << e.button : 0; }

  // listen starts passing the keyboard and mouse over the canvas on.
  listen() {
    const c = this.canvas;
    const on = (type, fn, opts) => { c.addEventListener(type, fn, opts); return () => c.removeEventListener(type, fn, opts); };
    const stops = [
      on("keydown", (e) => {
        const sym = keysym(e);
        if (!sym) return;
        e.preventDefault();
        this.down.set(e.code, sym);
        this.key(sym, true);
      }),
      on("keyup", (e) => {
        const sym = this.down.get(e.code) || keysym(e);
        if (!sym) return;
        e.preventDefault();
        this.down.delete(e.code);
        this.key(sym, false);
      }),
      // Pointer events, so a finger on a phone works the way a mouse does.
      on("pointerdown", (e) => {
        c.focus({ preventScroll: true });
        c.setPointerCapture(e.pointerId);
        this.buttons |= this.bit(e);
        this.pointer(e);
        e.preventDefault();
      }),
      on("pointerup", (e) => { this.buttons &= ~this.bit(e); this.pointer(e); e.preventDefault(); }),
      on("pointercancel", () => { this.buttons = 0; }),
      on("pointermove", (e) => this.pointer(e)),
      on("wheel", (e) => { this.pointer(e, e.deltaY); e.preventDefault(); }, { passive: false }),
      on("contextmenu", (e) => e.preventDefault()),
      on("blur", () => { for (const sym of this.down.values()) this.key(sym, false); this.down.clear(); }),
    ];
    this.unlisten = () => stops.forEach((f) => f());
  }

  // press taps one key; type sends text, one key after another. Both are for
  // a phone's keyboard, which reports what was written rather than keys.
  press(sym) { this.key(sym, true); this.key(sym, false); }
  type(text) {
    for (const ch of text) {
      const cp = ch.codePointAt(0);
      this.press(ch === "\n" ? KEYSYMS.Enter : cp < 0x100 ? cp : 0x01000000 + cp);
    }
  }

  // sendCtrlAltDel is the one key combination a browser won't let through.
  sendCtrlAltDel() {
    const keys = [0xffe3, 0xffe9, 0xffff];
    keys.forEach((k) => this.key(k, true));
    keys.reverse().forEach((k) => this.key(k, false));
  }
}
