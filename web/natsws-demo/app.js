import { connect, JSONCodec } from "https://esm.sh/nats.ws@1.30.2";

const wsUrlEl = document.getElementById("wsUrl");
const nsEl = document.getElementById("namespace");
const userEl = document.getElementById("userId");
const messageIdEl = document.getElementById("messageId");
const titleEl = document.getElementById("title");
const descEl = document.getElementById("description");
const categoryEl = document.getElementById("category");
const boxEl = document.getElementById("box");

const statusEl = document.getElementById("status");
const subjectEl = document.getElementById("subject");
const unreadEl = document.getElementById("unread");
const eventsEl = document.getElementById("events");

const connectBtn = document.getElementById("connectBtn");
const disconnectBtn = document.getElementById("disconnectBtn");
const clearBtn = document.getElementById("clearBtn");
const triggerInsertedBtn = document.getElementById("triggerInsertedBtn");
const listBtn = document.getElementById("listBtn");
const getBtn = document.getElementById("getBtn");
const readBtn = document.getElementById("readBtn");
const deleteBtn = document.getElementById("deleteBtn");

let nc;
let sub;
const jc = JSONCodec();

function setStatus(v) {
  statusEl.textContent = v;
}

function setUnread(v) {
  unreadEl.textContent = String(v);
}

function setActionButtons(disabled) {
  triggerInsertedBtn.disabled = disabled;
  listBtn.disabled = disabled;
  getBtn.disabled = disabled;
  readBtn.disabled = disabled;
  deleteBtn.disabled = disabled;
}

function appendEvent(line) {
  const now = new Date().toISOString();
  eventsEl.textContent = `[${now}] ${line}\n${eventsEl.textContent}`;
}

function requireConnection() {
  if (!nc) {
    appendEvent("not connected");
    return false;
  }
  return true;
}

async function request(subject, payload) {
  if (!requireConnection()) return;
  const msg = await nc.request(subject, jc.encode(payload), { timeout: 2000 });
  try {
    return jc.decode(msg.data);
  } catch {
    return new TextDecoder().decode(msg.data);
  }
}

function currentMessage() {
  const now = new Date().toISOString();
  return {
    messageId: messageIdEl.value.trim(),
    userId: userEl.value.trim(),
    title: titleEl.value.trim(),
    description: descEl.value.trim(),
    category: categoryEl.value.trim(),
    box: boxEl.value.trim(),
    status: "unread",
    isDeleted: false,
    createdAt: now,
  };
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
    setActionButtons(false);

    sub = nc.subscribe(subject);
    appendEvent(`subscribed ${subject}`);

    (async () => {
      for await (const msg of sub) {
        try {
          const data = jc.decode(msg.data);
          if (msg.subject.endsWith(".inbox.unread.changed") && data && typeof data.unread === "number") {
            setUnread(data.unread);
          }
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
    setActionButtons(true);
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
  setActionButtons(true);
  setStatus("disconnected");
  setUnread("-");
  appendEvent("disconnected");
});

triggerInsertedBtn.addEventListener("click", async () => {
  if (!requireConnection()) return;
  const ns = nsEl.value.trim();
  const msg = currentMessage();
  const payload = {
    context: { id: `evt_${Date.now()}`, actor: "natsws-demo" },
    dataschema: "inbox.message.inserted.v1",
    data: { before: null, after: msg },
    source: "natsws-demo",
    time: new Date().toISOString(),
    specversion: "1.0",
    type: `${ns}.inbox.message.inserted`,
    namespace: ns,
  };

  await nc.publish(`${ns}.inbox.message.inserted`, jc.encode(payload));
  appendEvent(`published ${ns}.inbox.message.inserted ${JSON.stringify(msg)}`);
});

listBtn.addEventListener("click", async () => {
  const ns = nsEl.value.trim();
  const reply = await request(`${ns}.inbox.command.list`, { userId: userEl.value.trim(), limit: 20 });
  appendEvent(`reply ${ns}.inbox.command.list ${JSON.stringify(reply, null, 2)}`);
});

getBtn.addEventListener("click", async () => {
  const ns = nsEl.value.trim();
  const reply = await request(`${ns}.inbox.command.get`, {
    userId: userEl.value.trim(),
    messageId: messageIdEl.value.trim(),
  });
  appendEvent(`reply ${ns}.inbox.command.get ${JSON.stringify(reply, null, 2)}`);
});

readBtn.addEventListener("click", async () => {
  const ns = nsEl.value.trim();
  const reply = await request(`${ns}.inbox.command.read`, {
    userId: userEl.value.trim(),
    messageId: messageIdEl.value.trim(),
  });
  appendEvent(`reply ${ns}.inbox.command.read ${JSON.stringify(reply, null, 2)}`);
});

deleteBtn.addEventListener("click", async () => {
  const ns = nsEl.value.trim();
  const reply = await request(`${ns}.inbox.command.delete`, {
    userId: userEl.value.trim(),
    messageId: messageIdEl.value.trim(),
  });
  appendEvent(`reply ${ns}.inbox.command.delete ${JSON.stringify(reply, null, 2)}`);
});

clearBtn.addEventListener("click", () => {
  eventsEl.textContent = "";
});

setActionButtons(true);
setUnread("-");
