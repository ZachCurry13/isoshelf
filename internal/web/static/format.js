"use strict";

// Writing numbers, sizes and dates the way people read them.

// ---- Helpers ---------------------------------------------------------------

// plural writes "1 image" but "2 images".
function plural(count, word, plural) {
  if (count === 1) return `${count} ${word}`;
  return `${count} ${plural || word + "s"}`;
}

function formatBytes(bytes) {
  if (!bytes) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  while (bytes >= 1024 && i < units.length - 1) { bytes /= 1024; i++; }
  return `${bytes.toFixed(i === 0 || bytes >= 100 ? 0 : 1)} ${units[i]}`;
}

// Speeds and the speed limit on the downloads bar are said in one unit,
// bytes or bits a second. Clicking them switches, and the browser remembers.
let speedInBits = false;
try { speedInBits = localStorage.getItem("isoshelf.speed") === "bits"; } catch { /* no storage: bytes */ }

function formatSpeed(bytesPerSecond) {
  if (!speedInBits) return `${formatBytes(bytesPerSecond)}/s`;
  const mbit = bytesPerSecond * 8 / 1e6;
  return `${mbit.toFixed(mbit >= 100 ? 0 : 1)} Mbit/s`;
}

function switchSpeedUnit() {
  speedInBits = !speedInBits;
  try { localStorage.setItem("isoshelf.speed", speedInBits ? "bits" : "bytes"); } catch { /* not remembered */ }
}

// plainDate is a day as people write it, "12 Mar 2025", leaving the year off
// when it is this one.
function plainDate(date) {
  const year = date.getFullYear() === new Date().getFullYear() ? undefined : "numeric";
  return date.toLocaleDateString(undefined, { day: "numeric", month: "short", year });
}

// agoWords says how long ago something was in words: minutes, hours, days and
// weeks for about a month, then the date.
function agoWords(iso, today) {
  const then = new Date(iso);
  const seconds = Math.round((Date.now() - then.getTime()) / 1000);
  if (today && seconds < 86400) return "today";
  if (seconds < 60) return "just now";
  const number = (n, unit) => `${n} ${unit}${n === 1 ? "" : "s"} ago`;
  const minutes = Math.round(seconds / 60);
  if (minutes < 60) return number(minutes, "minute");
  const hours = Math.round(minutes / 60);
  if (seconds < 86400) return number(Math.max(hours, 1), "hour");
  const days = Math.floor(seconds / 86400);
  if (days === 1) return "yesterday";
  if (days < 7) return number(days, "day");
  if (days < 30) return number(Math.floor(days / 7), "week");
  return plainDate(then);
}

// plainDateTime is a date and time for a tooltip, with am and pm in lowercase.
function plainDateTime(date) {
  return date.toLocaleString().replace(/\b([AP])M\b/g, (m) => m.toLowerCase());
}

// timeAgo is for things that just happened.
function timeAgo(iso) {
  return agoWords(iso, false);
}
