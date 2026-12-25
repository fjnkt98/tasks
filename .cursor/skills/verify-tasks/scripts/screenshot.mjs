#!/usr/bin/env node
import { spawn } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname } from "node:path";

const url = process.argv[2];
const outPath = process.argv[3];
const cookie = process.argv[4] ?? "";
if (!url || !outPath) {
  console.error("usage: screenshot.mjs URL OUT.png [session_token]");
  process.exit(2);
}

mkdirSync(dirname(outPath), { recursive: true });

const port = 9222 + Math.floor(Math.random() * 1000);
const chrome = spawn(
  "google-chrome",
  [
    "--headless=new",
    "--disable-gpu",
    "--no-sandbox",
    `--remote-debugging-port=${port}`,
    "--user-data-dir=/tmp/tasks-verify-chrome-" + port,
    "about:blank",
  ],
  { stdio: "ignore" },
);

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function waitForDebugger() {
  for (let i = 0; i < 50; i++) {
    try {
      const res = await fetch(`http://127.0.0.1:${port}/json/version`);
      if (res.ok) {
        return await res.json();
      }
    } catch {
      // Chrome is still starting.
    }
    await sleep(100);
  }
  throw new Error("chrome debugger did not start");
}

function cdp(wsUrl) {
  const ws = new WebSocket(wsUrl);
  let nextId = 1;
  const pending = new Map();
  ws.addEventListener("message", (event) => {
    const msg = JSON.parse(event.data);
    if (msg.id && pending.has(msg.id)) {
      const { resolve, reject } = pending.get(msg.id);
      pending.delete(msg.id);
      if (msg.error) {
        reject(new Error(JSON.stringify(msg.error)));
      } else {
        resolve(msg.result);
      }
    }
  });
  const ready = new Promise((resolve, reject) => {
    ws.addEventListener("open", resolve);
    ws.addEventListener("error", reject);
  });
  return {
    ready,
    send(method, params = {}) {
      const id = nextId++;
      ws.send(JSON.stringify({ id, method, params }));
      return new Promise((resolve, reject) => {
        pending.set(id, { resolve, reject });
      });
    },
    close() {
      ws.close();
    },
  };
}

try {
  const version = await waitForDebugger();
  const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const page = targets.find((t) => t.type === "page") ?? targets[0];
  const client = cdp(page.webSocketDebuggerUrl ?? version.webSocketDebuggerUrl);
  await client.ready;
  await client.send("Network.enable");
  await client.send("Page.enable");
  if (cookie) {
    const parsed = new URL(url);
    await client.send("Network.setCookie", {
      name: "session_token",
      value: cookie,
      url: parsed.origin,
      path: "/",
      httpOnly: true,
    });
  }
  await client.send("Page.navigate", { url });
  await sleep(800);
  const shot = await client.send("Page.captureScreenshot", { format: "png" });
  writeFileSync(outPath, Buffer.from(shot.data, "base64"));
  client.close();
} catch (err) {
  console.error(err);
  process.exitCode = 1;
} finally {
  chrome.kill("SIGTERM");
}
