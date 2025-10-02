/**
 * UI для URUS PM (uruspmui)
 *
 * Функционал:
 * - График PM2.5 и PM10 (Chart.js)
 * - Коррекция PM по влажности
 * - Отображение температуры и влажности со сглаживанием
 * - Скрытие полей laser_status
 * - BIN и дополнительные параметры
 * - Кнопка завершения работы
 * - Регистрация Service Worker
 */

"use strict";

/* --- Глобальные переменные --- */
let lastHumidity = null;
let lastTemperature = null;
let abortController = null;
let chart = null;

let chartData = {
  labels: [],
  datasets: [
    {
      label: "PM2.5",
      data: [],
      borderColor: "rgba(75,192,192,1)",
      borderWidth: 2,
      fill: false,
      tension: 0.3
    },
    {
      label: "PM10",
      data: [],
      borderColor: "rgba(255,99,132,1)",
      borderWidth: 2,
      fill: false,
      tension: 0.3
    }
  ]
};

/* --- Сглаживание --- */
function smoothHumidity(newVal) {
  if (lastHumidity === null) {
    lastHumidity = newVal;
    return newVal;
  }
  let alpha = newVal > lastHumidity ? 0.85 : 0.4;
  lastHumidity = alpha * newVal + (1 - alpha) * lastHumidity;
  return lastHumidity;
}

function smoothTemperature(newVal) {
  if (lastTemperature === null) {
    lastTemperature = newVal;
    return newVal;
  }
  let alpha = newVal > lastTemperature ? 0.85 : 0.35;
  lastTemperature = alpha * newVal + (1 - alpha) * lastTemperature;
  return lastTemperature;
}

/* --- Конфиги отображения --- */
const fieldsBlacklist = ["fan_rev_count", "laser_status", "laser_status_table"];
const fieldsBlacklistPrefixes = ["laser_status", "laser_"];

const mapFieldToName = {
  temperature: "Температура",
  humidity: "Влажность",
  pmb: "PM2.5",
  pmc: "PM10",
  pma: "PM1",
};

const mapFieldToUnit = {
  humidity: "%",
  temperature: "°C",
  pma: "мкг/м³",
  pmb: "мкг/м³",
  pmc: "мкг/м³",
  pm25corr: "мкг/м³",
  pm10corr: "мкг/м³",
  pmCorrSum: "мкг/м³",
  pmSum: "мкг/м³",
};

const mapPMSum = {
  pmCorrSum: {
    name: "Общая запыленность",
    description: "С коррекцией по влажности",
    unit: "мкг/м³",
  },
  pmSum: {
    name: "Общая запыленность",
    description: "",
    unit: "мкг/м³",
  },
};

const fieldDivideFactor = {
  temperature: 100.0,
  humidity: 1000.0,
  pma: 1000.0,
  pmb: 1000.0,
  pmc: 1000.0,
  pm25corr: 1000.0,
  pm10corr: 1000.0,
  pmCorrSum: 1000.0,
  pmSum: 1000.0,
};

const fieldPrecision = {
  pm25corr: 2,
  pm10corr: 2,
  pmCorrSum: 2,
  pmSum: 2,
  pmb: 2,
  pmc: 2,
  pma: 2,
  temperature: 2,
  humidity: 1,
};

const pmCorrInfo = {
  pm25corr: {
    name: "PM2.5",
    description: "С коррекцией по влажности",
    k: 0.61,
    bins: ["bin0", "bin1", "bin2", "bin3", "bin4", "bin5", "bin6"],
    humidity: "humidity",
    sp: "sampling_period",
    sfr: "sample_flow_rate",
    rawValue: "pmb",
    avgLastTwo: false,
  },
  pm10corr: {
    name: "PM10",
    description: "С коррекцией по влажности",
    k: 0.61,
    bins: [
      "bin0", "bin1", "bin2", "bin3", "bin4", "bin5", "bin6",
      "bin7", "bin8", "bin9", "bin10", "bin11",
    ],
    humidity: "humidity",
    sp: "sampling_period",
    sfr: "sample_flow_rate",
    rawValue: "pmc",
    avgLastTwo: false,
  },
};

const STATUS = {
  OK: { text: "Подключен", color: "green" },
  ERROR: { text: "Ошибка", color: "red" },
  WAITING: { text: "Ожидание...", color: "yellow" },
  NOT_CONNECTED: { text: "Не подключен", color: "red" },
};

let selectedMenuElement = "measurements";

/* --- Утилиты --- */
function logDebug(...args) { console.log(...args); }
function logError(...args) { console.error(...args); }

/* --- Коррекция PM --- */
const pmCorrHumidityThreshold = 35.0;
const pmCorrRo = 1.65;
const pmCorrMeanDiameters = [0.405, 0.56, 0.83, 1.15, 1.5, 2, 2.65, 3.5, 4.6, 5.85, 7.25, 9, 11, 13, 15, 17, 19, 21, 23.5, 26.5, 29.5, 32.5, 35.5, 38.5];

function corrPMx(k, sfr, sp, hum, rawPm, bins, avgLastTwo = false) {
  try {
    let sfrNum = Number(sfr) / 100.0;
    let spNum = Number(sp) / 100.0;
    let humNum = Number(hum) / 1000.0;
    if (!Number.isFinite(sfrNum) || !Number.isFinite(spNum) || sfrNum <= 0 || spNum <= 0) {
      return Number(rawPm) || 0;
    }
    if (humNum < pmCorrHumidityThreshold) {
      return Number(rawPm) || 0;
    }
    if (humNum >= 100.0) {
      humNum = 99.0;
    }
    if (!Array.isArray(bins) || bins.length === 0 || bins.every(v => (Number(v) || 0) === 0)) {
      return Number(rawPm) || 0;
    }

    let res = 0.0;
    for (let i = 0; i < bins.length; i++) {
      const b = Number(bins[i]) || 0;
      const d = pmCorrMeanDiameters[i];
      const dDry = d / Math.cbrt(1 + (k * humNum) / (100.0 - humNum));
      let binRes = (b * pmCorrRo * Math.PI * (dDry ** 3)) / (6.0 * sfrNum * spNum);
      if (avgLastTwo && i === bins.length - 1 && bins.length >= 2) {
        binRes /= 2.0;
      }
      res += binRes;
    }
    return Number.isFinite(res) ? res : (Number(rawPm) || 0);
  } catch {
    return Number(rawPm) || 0;
  }
}

function getCorrPmValue(pmInfo, data) {
  try {
    const sfr = Number(data[pmInfo.sfr]);
    const sp = Number(data[pmInfo.sp]);
    const hum = Number(data[pmInfo.humidity]);
    const rawPmValue = Number(data[pmInfo.rawValue]) || 0;
    if (!Number.isFinite(sfr) || sfr <= 0 || !Number.isFinite(sp) || sp <= 0 || !Number.isFinite(hum)) {
      return rawPmValue;
    }
    const bins = pmInfo.bins.map(bin => Number(data[bin]) || 0);
    if (bins.every(v => v === 0)) {
      return rawPmValue;
    }
    return corrPMx(pmInfo.k, sfr, sp, hum, rawPmValue, bins, pmInfo.avgLastTwo);
  } catch (e) {
    logError(`Ошибка коррекции PM: ${e.message}`);
    return Number(data[pmInfo.rawValue]) || 0;
  }
}

/* --- Утилиты отображения --- */
function getValueWithUnit(value, field) {
  const normalizedField = String(field || "").toLowerCase();
  let num = Number(value);
  if (normalizedField === "temperature") {
    num = num / 100.0 - 273.15;
  } else {
    num /= fieldDivideFactor[normalizedField] || 1;
  }
  const prec = fieldPrecision[normalizedField] ?? 2;
  return mapFieldToUnit[normalizedField]
    ? `${num.toFixed(prec)} ${mapFieldToUnit[normalizedField]}`
    : num.toFixed(prec);
}

function showError(text) {
  const err = document.getElementById("error");
  err.innerHTML = text;
  err.classList.add("visible");
  document.querySelectorAll("[data-menu-element]").forEach(el => el.classList.remove("visible"));
}

function showMenuElement(name) {
  document.querySelectorAll("[data-menu-element]").forEach(el => el.classList.remove("visible"));
  const element = document.querySelector(`[data-menu-element="${name}"]`);
  if (element) {
    element.classList.add("visible");
  }
  selectedMenuElement = name;
}

function showActivePage() {
  const err = document.getElementById("error");
  err.classList.remove("visible");
  const el = document.getElementById(selectedMenuElement);
  if (el) {
    el.classList.add("visible");
  }
}

function showInfo() {
  const info = document.getElementById("info");
  if (info) {
    info.classList.add("visible");
  }
}

function setModel(value) { document.getElementById("model").innerHTML = value; }
function setLastPoolTime(v) { document.getElementById("poll_time").innerHTML = v; }
function setVersion(value) { document.getElementById("version").innerHTML = value; }
function setSoftware(value) { document.getElementById("software").innerHTML = value; }
function setStatus(value) {
  const el = document.getElementById("status");
  el.innerHTML = value.text;
  el.className = "soft-value " + value.color;
}

function setMeasurements(children) { document.getElementById("measurements").replaceChildren(...children); }
function setOtherMeasurements(children) { document.getElementById("other").replaceChildren(...children); }

function findBinFields(config, data) {
  return Object.keys(data)
    .filter(field => config.regex.test(field))
    .map(field => {
      const m = field.match(config.regex);
      return { field, number: m ? m[1] : undefined, value: data[field] };
    })
    .filter(f => f.number !== undefined && f.value !== undefined)
    .sort((a, b) => Number(a.number) - Number(b.number));
}

function mkMeasurementRow(name, value, description = "") {
  const widget = document.createElement("div");
  widget.className = "widget";
  widget.innerHTML = `
    <div class="measurement">
      <div class="measurement-name">${name}${description ? `<div class="measurement-description">${description}</div>` : ""}</div>
      <div class="measurement-value">${value}</div>
    </div>`;
  return widget;
}

function mkGroupMeasurementRow(name, items) {
  const widget = document.createElement("div");
  widget.className = "widget widget--group";
  widget.innerHTML = `
    <div class="measurement-name">${name}</div>
    <div class="group-items">
      ${items.map(item => `<div class="group-item"><div class="group-item__name">${item.name}</div><div class="group-item__value">${item.value}</div></div>`).join("")}
    </div>`;
  return widget;
}

function isBlacklistedField(field) {
  return fieldsBlacklist.includes(field) || fieldsBlacklistPrefixes.some(p => field.startsWith(p));
}

function mkDuplicatedRows({ name, fieldKey, description = "", value, count = 1 }) {
  const rows = [];
  const pretty = getValueWithUnit(value, fieldKey);
  for (let i = 0; i < count; i++) {
    const row = mkMeasurementRow(name, pretty, description);
    row.dataset.fieldKey = fieldKey;
    rows.push(row);
  }
  return rows;
}

/* --- API --- */
async function pollDevice() {
  if (abortController) {
    abortController.abort();
  }
  abortController = new AbortController();
  const r = await fetch("/api/poll", { cache: "no-store", signal: abortController.signal });
  if (!r.ok) {
    throw new Error(`HTTP ${r.status}`);
  }
  return await r.json();
}

/* --- Обновление графика --- */
function updateChart(pm25, pm10) {
  if (!chart) {
    return;
  }
  const now = new Date().toLocaleTimeString();
  chartData.labels.push(now);
  chartData.datasets[0].data.push(pm25);
  chartData.datasets[1].data.push(pm10);
  if (chartData.labels.length > 20) {
    chartData.labels.shift();
    chartData.datasets[0].data.shift();
    chartData.datasets[1].data.shift();
  }
  chart.update();
}

/* --- Основной цикл опроса --- */
function poll() {
  pollDevice()
    .then(resp => {
      setLastPoolTime(new Date().toLocaleTimeString());
      const payload = resp && typeof resp === "object" && "data" in resp ? resp.data || {} : resp || {};
      if (!resp) {
        showError("Не удалось считать данные");
        setStatus(STATUS.NOT_CONNECTED);
        showInfo();
        return;
      }

      if (!payload || Object.keys(payload).length === 0) {
        showError("Нет данных");
        setStatus(STATUS.WAITING);
        showInfo();
        return;
      }

      const lower = {}; for (const [k, v] of Object.entries(payload)) lower[k.toLowerCase()] = v;
      const data = Object.keys(lower).filter(f => !isBlacklistedField(f)).reduce((acc, f) => { acc[f] = lower[f]; return acc; }, {});
      setMeasurements([]);

      const pmaValue = Number(data["pma"]) || 0;
      const pmbRaw = Number(data["pmb"]) || 0;
      const pmcRaw = Number(data["pmc"]) || 0;
      const pm25corrValue = getCorrPmValue(pmCorrInfo.pm25corr, data);
      const pm10corrValue = getCorrPmValue(pmCorrInfo.pm10corr, data);

      const pmSum = pmaValue + pmbRaw + pmcRaw;
      const pm25Eff = Number.isFinite(pm25corrValue) ? pm25corrValue : pmbRaw;
      const pm10Eff = Number.isFinite(pm10corrValue) ? pm10corrValue : pmcRaw;
      const pmCorrSum = pmaValue + pm25Eff + pm10Eff;

      const measurements = [];
      measurements.push(mkMeasurementRow(mapPMSum.pmCorrSum.name, getValueWithUnit(pmCorrSum, "pmCorrSum"), mapPMSum.pmCorrSum.description));
      measurements.push(mkMeasurementRow(mapPMSum.pmSum.name, getValueWithUnit(pmSum, "pmSum"), mapPMSum.pmSum.description));

      const rawTemp = (Number(data["temperature"]) / 100.0 - 273.15) || 0;
      const smoothedTemp = smoothTemperature(rawTemp);
      measurements.push(mkMeasurementRow(mapFieldToName["temperature"], `${smoothedTemp.toFixed(1)} °C`));

      if ("humidity_overflow" in data && data["humidity_overflow"]) {
        measurements.push(mkMeasurementRow("Влажность", "100.0 % (overflow)"));
      } else {
        const rawHumidity = (Number(data["humidity"]) || 0) / 1000.0;
        const smoothedHumidity = smoothHumidity(rawHumidity);
        measurements.push(mkMeasurementRow(mapFieldToName["humidity"], `${smoothedHumidity.toFixed(2)} %`));
      }

      measurements.push(...mkDuplicatedRows({ name: mapFieldToName["pmb"], fieldKey: "pmb", value: pmbRaw }));
      measurements.push(...mkDuplicatedRows({ name: mapFieldToName["pmc"], fieldKey: "pmc", value: pmcRaw }));
      measurements.push(...mkDuplicatedRows({ name: pmCorrInfo.pm25corr.name, fieldKey: "pm25corr", description: pmCorrInfo.pm25corr.description, value: pm25Eff }));
      measurements.push(...mkDuplicatedRows({ name: pmCorrInfo.pm10corr.name, fieldKey: "pm10corr", description: pmCorrInfo.pm10corr.description, value: pm10Eff }));
      measurements.push(mkMeasurementRow(mapFieldToName["pma"], getValueWithUnit(pmaValue, "pma")));

      const otherMeasurements = Object.values({
        BIN: { name: "BIN", regex: /^bin(\d+)$/ },
        BinMtof: { name: "BinMtof", regex: /^bin_(\d+)m_tof$/ },
      })
        .map(cfg => {
          const items = findBinFields(cfg, data).map(f => ({ name: `${f.number}`, value: getValueWithUnit(f.value, f.field) }));
          if (items.length === 0) {
            return null;
          }
          return mkGroupMeasurementRow(cfg.name, items);
        })
        .filter(Boolean);

      setOtherMeasurements(otherMeasurements);
      setMeasurements(measurements);
      showActivePage();

      setStatus(STATUS.OK);
      setModel("URUS-PM");
      setSoftware("URUS DustMeter");
      setVersion("1.0.0");
      showInfo();

      // обновляем график
      updateChart(pm25Eff / 1000.0, pm10Eff / 1000.0);
    })
    .catch(e => {
      logError(e);
      showError(`Не удалось загрузить данные${e?.message ? `: ${e.message}` : ""}`);
      setStatus(STATUS.ERROR);
    });
}

/* --- Инициализация --- */
function initChart() {
  const ctx = document.getElementById("pmChart").getContext("2d");
  chart = new Chart(ctx, {
    type: "line",
    data: chartData,
    options: {
      responsive: true,
      plugins: { legend: { display: true } },
      scales: { x: { display: true }, y: { beginAtZero: true } }
    }
  });
}

document.addEventListener("DOMContentLoaded", function () {
  poll();
  setInterval(poll, 1000);
  initChart();

  document.querySelectorAll("[data-menu]").forEach(el => {
    el.addEventListener("click", e => {
      e.preventDefault();
      const name = e.currentTarget.getAttribute("data-menu");
      showMenuElement(name);
    });
  });

  const shutdownBtn = document.getElementById("shutdownBtn");
  if (shutdownBtn) {
    shutdownBtn.addEventListener("click", async () => {
      if (confirm("Вы действительно хотите завершить работу приложения?")) {
        try {
          await fetch("/shutdown");
          document.getElementById("status").innerText = "Отключено";
          document.querySelector(".main").innerHTML = "<h2>Приложение остановлено</h2>";
        } catch {
          alert("Ошибка: не удалось отправить команду завершения.");
        }
      }
    });
  }
});

// ✅ Регистрация Service Worker
if ("serviceWorker" in navigator) {
  window.addEventListener("load", () => {
    navigator.serviceWorker
      .register("assets/service-worker.js")
      .then((reg) => {
        console.log("✅ Service Worker зарегистрирован:", reg.scope);
      })
      .catch((err) => {
        console.error("❌ Ошибка регистрации Service Worker:", err);
      });
  });
}
