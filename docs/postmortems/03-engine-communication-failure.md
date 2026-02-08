# Incident Postmortem: Communication Failure with Order Matching Engine

**Document:** Incident Postmortem  
**Scenario:** مشکل در ارتباط با سرویس‌ها — when communication with a microservice (e.g. Order Matching Engine) fails  
**Template:** Fill after incident

---

## 1. Summary

| Field | Value |
|-------|--------|
| **Incident title** | |
| **Date / time (start)** | |
| **Date / time (resolved)** | |
| **Severity** | Critical / High / Medium / Low |
| **Services affected** | Order Service ↔ Matching Engine, API Gateway ↔ services |
| **Impact** | e.g. Orders not matched, timeouts, partial outages |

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

- **Primary cause:** (e.g. network partition, gRPC timeout, DNS, TLS, broker unavailable)
- **Contributing factors:** (e.g. no retries, tight timeouts, single point of failure)

---

## 4. Impact assessment

- **User impact:** (e.g. orders stuck in PENDING, failed submissions)
- **Data integrity:** (e.g. at-most-once vs at-least-once delivery, idempotency)
- **SLA:** (e.g. gRPC error rate, P99 latency to Matching Engine)

---

## 5. Resolution and mitigation

- **Immediate:** (e.g. restart Matching Engine, fix network policy, scale pods)
- **Short-term:** (e.g. gRPC retries with backoff, health checks, readiness probes)
- **Long-term:** (e.g. service mesh, better timeouts, runbooks for On-Call Engineer)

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
- Architecture: (component/deployment diagrams)
