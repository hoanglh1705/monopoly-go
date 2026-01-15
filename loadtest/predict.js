import http from "k6/http";
import { check, sleep } from "k6";

function renderHtmlReport(data) {
  const metrics = data.metrics || {};
  const rows = Object.keys(metrics)
    .sort()
    .map((name) => {
      const metric = metrics[name];
      const vals = metric.values || {};
      const count = vals.count ?? "";
      const avg = vals.avg ?? "";
      const p95 = vals["p(95)"] ?? "";
      const max = vals.max ?? "";
      return `<tr><td>${name}</td><td>${count}</td><td>${avg}</td><td>${p95}</td><td>${max}</td></tr>`;
    })
    .join("");

  return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>k6 Summary - Predict</title>
  <style>
    body { font-family: Arial, sans-serif; margin: 24px; }
    table { border-collapse: collapse; width: 100%; }
    th, td { border: 1px solid #ddd; padding: 8px; }
    th { background: #f4f4f4; text-align: left; }
    caption { text-align: left; font-weight: bold; margin-bottom: 8px; }
  </style>
</head>
<body>
  <caption>k6 Summary - Predict</caption>
  <table>
    <thead>
      <tr>
        <th>Metric</th>
        <th>Count</th>
        <th>Avg</th>
        <th>P95</th>
        <th>Max</th>
      </tr>
    </thead>
    <tbody>
      ${rows}
    </tbody>
  </table>
</body>
</html>`;
}

const BASE_URL = __ENV.BASE_URL || "http://localhost:8082";

export const options = {
  scenarios: {
    predict: {
      executor: "constant-vus",
      vus: 10,
      duration: "30s",
    },
  },
};

const predictBody = JSON.stringify({
  revealed: [
    { row: 1, col: 1, outcome: 2 },
    { row: 1, col: 2, outcome: 2 },
    { row: 1, col: 3, outcome: 1 },
    { row: 1, col: 4, outcome: 1 },
    { row: 2, col: 1, outcome: 2 },
  ],
});

const headers = { "Content-Type": "application/json" };

export default function () {
  const res = http.post(`${BASE_URL}/predict`, predictBody, { headers });
  const ok = check(res, {
    "predict status 200": (r) => r.status === 200,
  });
  if (!ok) {
    console.error(`predict error: status=${res.status} body=${res.body}`);
  }
  sleep(0.1);
}

export function handleSummary(data) {
  return {
    "loadtest/predict-report.html": renderHtmlReport(data),
    "loadtest/predict-summary.json": JSON.stringify(data, null, 2),
  };
}
