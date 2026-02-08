# Incident Postmortem: Service Disruption (Order Services)

**Document:** Incident Postmortem  
**Scenario:** اختلال در سرویس‌های سفارش — when order services are disrupted or experience processing delay  
**Template:** Fill after incident

---

## 1. Summary

| Field | Value |
|-------|--------|
| **Incident title** | |
| **Date / time (start)** | |
| **Date / time (resolved)** | |
| **Severity** | Critical / High / Medium / Low |
| **Services affected** | Order Service, Matching Engine, API Gateway (list) |
| **Impact** | e.g. Users unable to place/cancel orders, delayed matches |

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

- **Primary cause:** (e.g. DB connection pool exhaustion, broker disconnect, deployment bug)
- **Contributing factors:** (e.g. missing timeouts, insufficient scaling)

---

## 4. Impact assessment

- **User impact:** (e.g. X% of order requests failed, Y orders delayed)
- **Data integrity:** (e.g. no duplicate matches, ledger consistent)
- **SLA:** (e.g. latency P99, availability %)

---

## 5. Resolution and mitigation

- **Immediate:** (e.g. restarted service, scaled replicas, reconnected to NATS)
- **Short-term:** (e.g. added circuit breaker, increased pool size)
- **Long-term:** (e.g. runbooks, auto-scaling, chaos drills)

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
