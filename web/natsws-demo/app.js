import { connect, JSONCodec } from "https://esm.sh/nats.ws@1.30.2";

const wsUrlEl = document.getElementById("wsUrl");
const nsEl = document.getElementById("namespace");
const userEl = document.getElementById("userId");
const statusEl = document.getElementById("status");
const subjectEl = document.getElementById("subject");
const eventsEl = document.getElementById("events");
const connectBtn = document.getElementById("connectBtn");
const disconnectBtn = document.getElementById("disconnectBtn");
const clearBtn = document.getElementById("clearBtn");

let nc;
let sub;
const jc = JSONCodec();

function setStatus(v) {
  statusEl.textContent = v;
}

function appendEvent(line) {
  const now = new Date().toISOString();
  eventsEl.textContent = `[${now}] ${line}\n${eventsEl.textContent}`;
}

connectBtn.addEventListener("click", async () => {
  if (nc) return;

  const subject = `${nsEl.value}.user.${userEl.value}.inbox.>`;
  subjectEl.textContent = subject;
  setStatus("connecting");

  try {
    nc = await connect({ servers: wsUrlEl.value.trim() });
    setStatus("connected");
    connectBtn.disabled = true;
    disconnectBtn.disabled = false;

    sub = nc.subscribe(subject);
    appendEvent(`subscribed ${subject}`);

    (async () => {
      for await (const msg of sub) {
        try {
          const data = jc.decode(msg.data);
          appendEvent(`${msg.subject} ${JSON.stringify(data, null, 2)}`);
        } catch {
          appendEvent(`${msg.subject} ${new TextDecoder().decode(msg.data)}`);
        }
      }
    })();

    (async () => {
      for await (const s of nc.status()) {
        appendEvent(`status ${s.type}`);
      }
    })();
  } catch (err) {
    appendEvent(`connect error: ${err.message}`);
    setStatus("error");
    nc = undefined;
  }
});

disconnectBtn.addEventListener("click", async () => {
  if (!nc) return;
  if (sub) sub.unsubscribe();
  await nc.drain();
  nc = undefined;
  sub = undefined;
  connectBtn.disabled = false;
  disconnectBtn.disabled = true;
  setStatus("disconnected");
  appendEvent("disconnected");
});

clearBtn.addEventListener("click", () => {
  eventsEl.textContent = "";
});
