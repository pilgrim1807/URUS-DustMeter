const fieldsBlacklist = ['fan_rev_count'];

const mapFieldsOrder = {
  temperature: 1,
  humidity: 2,
  pm10corr: 3,
  pm25corr: 4,
  pma: 5,
  pmb: 6,
  pmc: 7,
};

const mapFieldToName = {
  temperature: 'Температура',
  humidity: 'Влажность',
  pmb: 'PM2.5',
  pmc: 'PM10',
  pma: 'PM1',
};

const mapFieldToUnit = {
  humidity: '%',
  pmb: 'мкг/м³',
  pmc: 'мкг/м³',
  pma: 'мкг/м³',
  pm25corr: 'мкг/м³',
  pm10corr: 'мкг/м³',
  temperature: '°C',
};

const fieldDivideFactor = {
  pmb: 1000,
  pmc: 1000,
  pm25corr: 1000,
  pm10corr: 1000,
  pma: 1000,
};

const groupFields = {
  BIN: {
    name: 'BIN',
    regex: /^bin(\d+)$/,
  },
  BinMtof: {
    name: 'BinMtof',
    regex: /^bin_(\d+)m_tof$/,
  },
};

const fieldDescription = {
  sampling_period: 'Период выборки гистограмм в секундах x100',
  sample_flow_rate: 'Скорость потока пробы в мл/с x100',
  reject_count_glitch: 'Reject count Glitch',
  reject_count_log_tof: 'Reject count Log TOF',
  reject_count_ratio: 'Reject count Ratio',
  reject_count_out_of_range: 'Reject count Ratio out of range',
};

const pmCorrInfo = {
  pm25corr: {
    name: 'PM2.5',
    description: 'С коррекцией по влажности',
    k: 0.61,
    bins: ['bin0', 'bin1', 'bin2', 'bin3', 'bin4', 'bin5', 'bin6'],
    humidity: 'humidity',
    sp: 'sampling_period',
    sfr: 'sample_flow_rate',
    rawValue: 'pmb',
    avgLastTwo: true,
  },
  pm10corr: {
    name: 'PM10',
    description: 'С коррекцией по влажности',
    k: 0.61,
    bins: ['bin0', 'bin1', 'bin2', 'bin3', 'bin4', 'bin5', 'bin6', 'bin7', 'bin8', 'bin9', 'bin10', 'bin11'],
    humidity: 'humidity',
    sp: 'sampling_period',
    sfr: 'sample_flow_rate',
    rawValue: 'pmc',
    avgLastTwo: false,
  },
};

const STATUS = {
  OK: {
    text: 'Подключен',
    color: 'green',
  },
  ERROR: {
    text: 'Ошибка',
    color: 'red',
  },
  WAITING: {
    text: 'Ожидание...',
    color: 'yellow',
  },
  NOT_CONNECTED: {
    text: 'Не подключен',
    color: 'red',
  },
};

let selectedMenuElement = 'measurements';

const pmCorrHumidityThreshold = 35.0;
const pmCorrRo = 1.65;
const pmCorrMeanDiameters = [
  0.405, 0.56, 0.83, 1.15, 1.5, 2, 2.65, 3.5, 4.6, 5.85, 7.25, 9, 11, 13, 15, 17, 19, 21, 23.5, 26.5, 29.5, 32.5, 35.5, 38.5,
];

function corrPMx(k, sfr, sp, hum, rawPmValue, bins, avgLastTwo) {
  if (hum < pmCorrHumidityThreshold) {
    return rawPmValue;
  }

  if (bins.length > pmCorrMeanDiameters.length) {
    throw new Error(`maximum number of bins is: ${pmCorrMeanDiameters.length}, but called with: ${bins.length}`);
  }

  if (sfr === 0) {
    throw new Error('sample flow rate == 0');
  }

  if (sp === 0) {
    throw new Error('sampling period == 0');
  }

  // normalize values
  if (hum >= 100.0) {
    hum = 99.0;
  }

  sfr = sfr / 100.0;
  sp = sp / 100.0;

  let res = 0.0;
  const numBins = bins.length;
  for (let i = 0; i < numBins; i++) {
    const b = bins[i];
    const d = pmCorrMeanDiameters[i];
    let binRes = (b * pmCorrRo * Math.PI * ((d * d * d) / (1.0 + (k * hum) / (100.0 - hum)))) / (6 * sfr * sp);
    if (avgLastTwo && i === numBins - 1) {
      binRes /= 2.0;
    }
    res += binRes;
  }

  return res;
}

function getCorrPmValue(pmInfo, data) {
  try {
    return corrPMx(
      pmInfo.k,
      data[pmInfo.sfr],
      data[pmInfo.sp],
      data[pmInfo.humidity],
      data[pmInfo.rawValue],
      pmInfo.bins.map((bin) => data[bin]),
      pmInfo.avgLastTwo
    );
  } catch (e) {
    console.log(e);
    return null;
  }
}

function getValueWithUnit(value, field) {
  if (typeof value === 'undefined' || value === null) {
    return 'Нет данных';
  }

  const divideFactor = fieldDivideFactor[field] || 1;

  if (mapFieldToUnit[field]) {
    return `${(value / divideFactor).toFixed(2)} ${mapFieldToUnit[field]}`;
  }
  return value / divideFactor;
}

async function pollDevice() {
  const response = await fetch('/api/poll');
  const respJson = await response.json();
  return respJson;
}

function showError(text) {
  const err = document.getElementById('error');
  err.innerHTML = text;
  err.classList.add('visible');

  const menuItems = document.querySelectorAll('[data-menu-element]');
  for (let i = 0; i < menuItems.length; i++) {
    menuItems[i].classList.remove('visible');
  }
}

function showMenuElement(name) {
  const menuItems = document.querySelectorAll('[data-menu-element]');
  for (let i = 0; i < menuItems.length; i++) {
    menuItems[i].classList.remove('visible');
  }
  const element = document.querySelector(`[data-menu-element="${name}"]`);
  element.classList.add('visible');

  selectedMenuElement = name;
}

function showActivePage() {
  const err = document.getElementById('error');
  err.classList.remove('visible');

  const meas = document.getElementById(selectedMenuElement);
  meas.classList.add('visible');
}

function showInfo() {
  const info = document.getElementById('info');
  info.classList.add('visible');
}

function setModel(value) {
  const el = document.getElementById('model');
  el.innerHTML = value;
}

function setLastPoolTime(value) {
  const el = document.getElementById('poll_time');
  el.innerHTML = value;
}

function setStatus(value) {
  const el = document.getElementById('status');
  el.innerHTML = value.text;
  el.className = 'soft-value';
  el.classList.add(value.color);
}

function setVersion(value) {
  const el = document.getElementById('version');
  el.innerHTML = value;
}

function setSoftware(value) {
  const el = document.getElementById('software');
  el.innerHTML = value;
}

function setMeasurements(children) {
  const el = document.getElementById('measurements');
  el.replaceChildren(...children);
}

function setOtherMeasurements(children) {
  const el = document.getElementById('other');
  el.replaceChildren(...children);
}

function findBinFields(config, data) {
  const binFields = Object.keys(data).filter((field) => {
    return field.match(config.regex);
  });
  return binFields
    .map((field) => {
      let binNumber = field.match(config.regex)[1];
      return {
        field: field,
        number: binNumber,
        value: data[field],
      };
    })
    .filter((field) => typeof field.number != 'undefined' && typeof field.value !== 'undefined')
    .sort((a, b) => a.number - b.number);
}

function mkMeasurementRow(name, value, description = '') {
  const widget = document.createElement('div');
  widget.className = 'widget';
  widget.innerHTML = `
        <div class="measurement">
          <div class="measurement-name">
            ${name}
            ${description ? `<div class="measurement-description">${description}</div>` : ''}
          </div>
          <div class="measurement-value">${value}</div>
        </div>
    `;
  return widget;
}

function mkGroupMeasurementRow(name, items) {
  const widget = document.createElement('div');
  widget.className = 'widget widget--group';
  widget.innerHTML = `
        <div class="measurement-name">${name}</div>
        <div class="group-items">
          ${items
            .map(
              (item) => `<div class="group-item">
                          <div class="group-item__name">${item.name}</div>
                          <div class="group-item__value">
                            ${item.value}
                          </div>
                        </div>`
            )
            .join('')}
        </div>
    `;
  return widget;
}

function mkTableMeasurementRow(name, value, description) {
  const widget = document.createElement('div');
  widget.className = 'table-item';
  widget.innerHTML = `
        <div class="measurement">
          <div class="measurement-name">
            ${name}
            ${description ? `<div class="measurement-description">${description}</div>` : ''}
          </div>
          <div class="measurement-value">${value}</div>
        </div>
    `;
  return widget;
}

function poll() {
  pollDevice()
    .then((resp) => {
      setLastPoolTime(new Date().toLocaleTimeString());

      if (!resp || !resp.data) {
        showError('Не удалось считать данные');
        setStatus(STATUS.NOT_CONNECTED);
        showInfo();
        return;
      }

      if (Object.keys(resp.data) == 0) {
        showError('Нет данных');
        setStatus(STATUS.WAITING);
        showInfo();
        return;
      }

      setMeasurements([]);

      const data = Object.keys(resp.data)
        .filter((field) => !fieldsBlacklist.includes(field))
        .reduce((acc, field) => {
          acc[field] = resp.data[field];
          return acc;
        }, {});

      const measurements = [
        ...Object.keys(mapFieldToName).map((field) => {
          const measurementRow = mkMeasurementRow(
            mapFieldToName[field],
            getValueWithUnit(data[field], field),
            fieldDescription[field]
          );
          measurementRow.dataset.fieldKey = field; // Сохраняем ключ в data-атрибут
          return measurementRow;
        }),
        ...Object.keys(pmCorrInfo)
          .map((field) => {
            const pmInfo = pmCorrInfo[field];
            const value = getCorrPmValue(pmInfo, data);
            if (value === null) return null;
            const measurementRow = mkMeasurementRow(pmInfo.name, getValueWithUnit(value, field), pmInfo.description);
            measurementRow.dataset.fieldKey = field; // Сохраняем ключ в data-атрибут
            return measurementRow;
          })
          .filter((row) => !!row),
      ];

      measurements.sort((a, b) => {
        const orderA = mapFieldsOrder[a.dataset.fieldKey] || Infinity;
        const orderB = mapFieldsOrder[b.dataset.fieldKey] || Infinity;
        return orderA - orderB;
      });

      console.log(measurements);

      const grouppedFields = [];
      const otherMeasurements = Object.values(groupFields).map((groupConfig) => {
        return mkGroupMeasurementRow(
          groupConfig.name,
          findBinFields(groupConfig, data).map((field) => {
            grouppedFields.push(field.field);
            return { name: `${field.number}`, value: getValueWithUnit(field.value, field.field) };
          })
        );
      });

      const widgetWithOtherMeasurements = document.createElement('div');
      widgetWithOtherMeasurements.className = 'widget widget--table';
      widgetWithOtherMeasurements.replaceChildren(
        ...Object.keys(data)
          .map((field) => {
            if (!mapFieldToName[field] && !grouppedFields.includes(field)) {
              return mkTableMeasurementRow(field, getValueWithUnit(data[field], field), fieldDescription[field]);
            }
            return null;
          })
          .filter((row) => !!row)
      );

      otherMeasurements.push(widgetWithOtherMeasurements);

      setOtherMeasurements(otherMeasurements);
      setMeasurements(measurements);
      showActivePage();
      setStatus(STATUS.OK);
      setModel('URUS-PM');
      setSoftware('URUS DustMeter');
      setVersion('1.0.0');
      showInfo();
    })
    .catch((e) => {
      console.error(e);
      showError('Не удалось загрузить данные');
      setStatus(STATUS.ERROR);
    });
}

document.addEventListener('DOMContentLoaded', function () {
  poll();
  setInterval(poll, 5000);

  document.querySelectorAll('[data-menu]').forEach((el) => {
    el.addEventListener('click', (e) => {
      const name = e.target.getAttribute('data-menu');
      showMenuElement(name);
    });
  });
});
