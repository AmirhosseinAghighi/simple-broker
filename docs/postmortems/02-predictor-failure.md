# Incident Postmortem: Predictor Service Failure

**Document:** Incident Postmortem  
**Scenario:** افت عملکرد سرویس پیش‌بین‌گر — when the predictor service fails to perform predictions correctly  
**Template:** Fill after incident

---

## 1. Summary

| Field | Value |
|-------|--------|
| **Incident title** | |
| **Date / time (start)** | |
| **Date / time (resolved)** | |
| **Severity** | Critical / High / Medium / Low |
| **Services affected** | Predictor / Analytics service (if implemented) |
| **Impact** | e.g. Incorrect or missing price/trend predictions, degraded UX |

---

## 2. Timeline

| Time (UTC) | Event |
|------------|--------|
| | First alert / report |
| | Mitigation started |
| | Root cause identified |
| | Fix deployed / service restored |
| | All-clear / postmortem scheduled |

---

## 3. Root cause

- **Primary cause:** (e.g. model timeout, bad input data, dependency failure)
- **Contributing factors:** (e.g. no fallback, insufficient monitoring)

---

## 4. Impact assessment

- **User impact:** (e.g. predictions unavailable or wrong, impact on trading decisions)
- **Data / correctness:** (e.g. cached stale data, wrong signals)
- **SLA:** (e.g. latency, accuracy metrics)

---

## 5. Resolution and mitigation

- **Immediate:** (e.g. disable predictor in UI, fallback to last-known values)
- **Short-term:** (e.g. add health checks, circuit breaker, fallback API)
- **Long-term:** (e.g. model retraining, A/B testing, observability)

---

## 6. Action items

| # | Action | Owner | Due |
|---|--------|--------|-----|
| 1 | | | |
| 2 | | | |

---

## 7. Lessons learned

- What went well:
- What could be improved:
- How to prevent recurrence:

---

## 8. References

- Runbook: (link)
- Dashboards: (Prometheus/Grafana)
- On-call: (rotation / owner)
