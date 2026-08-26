async function postJSON(url, body) {
  const response = await fetch(url, {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify(body || {})
  });
  const data = await response.json();
  if (!response.ok) {
    throw new Error(data.error || response.statusText);
  }
  return data;
}

function renderLights(state) {
  const lights = document.getElementById("lights");
  if (!lights) {
    return;
  }
  lights.innerHTML = "";
  state.sections.forEach(function (section) {
    const box = document.createElement("div");
    box.className = "light " + (state.broke_latch ? "bad" : "ok");
    box.innerHTML = "<strong>" + section.name + "</strong><span>" + section.state + "</span>";
    lights.appendChild(box);
  });
}

function renderAlarms(state) {
  const alarms = document.getElementById("alarms");
  if (!alarms) {
    return;
  }
  alarms.innerHTML = "";
  if (state.concentration_alarm) {
    const item = document.createElement("p");
    item.className = "alarm";
    item.textContent = "施胶浓度告警，胶泵闩锁已动作";
    alarms.appendChild(item);
  }
  if (state.broke_latch) {
    const item = document.createElement("p");
    item.className = "alarm";
    item.textContent = "损纸处理闩锁未复位";
    alarms.appendChild(item);
  }
}

function renderAudit(records) {
  const audit = document.getElementById("audit");
  if (!audit) {
    return;
  }
  audit.innerHTML = "";
  records.slice(-10).reverse().forEach(function (record) {
    const item = document.createElement("p");
    item.textContent = record.at + " " + record.section + " " + record.action + " " + record.detail;
    audit.appendChild(item);
  });
}

async function refresh() {
  try {
    const state = await postJSON("/api/state");
    renderLights(state);
    renderAlarms(state);
  } catch (err) {
    console.error(err);
  }
}

function bind(id, url, payload, done) {
  const form = document.getElementById(id);
  if (!form) {
    return;
  }
  form.addEventListener("submit", async function (event) {
    event.preventDefault();
    try {
      const data = await postJSON(url, payload ? payload() : {});
      if (done) {
        done(data);
      }
    } catch (err) {
      const result = document.getElementById("result");
      if (result) {
        result.textContent = "操作失败: " + err.message;
      }
    }
  });
}

function bindForms() {
  bind("speed-form", "/api/dry/speed", function () {
    return {moisture: parseFloat(document.getElementById("moisture").value)};
  });
  bind("drain-form", "/api/steam/drain");
  bind("lift-form", "/api/glue/lift");
  bind("stop-form", "/api/glue/stop");
  bind("stabilize-form", "/api/reel/stabilize", function () {
    return {speed: parseFloat(document.getElementById("speed").value)};
  });
  bind("nip-form", "/api/cal/nip");
  bind("alarm-clear-form", "/api/temp/alarm", function () {
    return {action: "clear"};
  });
  bind("pickup-form", "/api/broke/reset");
}

window.addEventListener("DOMContentLoaded", function () {
  bindForms();
  refresh();
  setInterval(refresh, 3000);
});
