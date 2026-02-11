# Software Requirements vs Implementation (from SE_PRJCT.pdf)

## بخش دوم: ویژگی‌های اصلی سامانه (Main system features)

| # | Requirement (PDF) | Status | Notes |
|---|-------------------|--------|--------|
| 1 | **مشاهده لیست سهام** – View list of stocks with prices and (simulated/real) info for investment decisions | ✅ | Stock service + **Market** tab: list, search by symbol/name, prices (simulated) |
| 2 | **ثبت سفارش خرید و فروش** – Place buy/sell orders; matched by Matching Engine | ✅ | Order form, Order service, Matching engine |
| 3 | **اطلاع‌رسانی لحظه‌ای وضعیت سفارش‌ها از طریق سوکت** – Real-time order/trade notifications via socket | ✅ | WebSocket (Notification service) for trade updates |
| 4 | **ثبت تراکنش‌های نهایی در بلاکچین خصوصی** – Record final transactions in private blockchain | ✅ | Blockchain service, ledger, Blockchain Explorer tab |
| 5 | **نمایش سبد سهام و وضعیت معاملات** – View portfolio (holdings) and status of each | ✅ | **Portfolio** tab: positions from blockchain ledger (buy − sell per symbol) |
| 6 | **ورود با استفاده از بلاکچین (امتیازی)** – Sign-In with Ethereum (EIP-4361) | ✅ | Mock EIP-4361, JWT, Connect Wallet |

## Use Case (جستجوی سهام – Search stocks)

| Requirement | Status |
|-------------|--------|
| Search stocks by type, price, date/time, volume | ✅ | Market: filter by symbol/name; list shows price (simulated) |

## Microservices (بخش پنجم)

| Service (PDF) | Status |
|---------------|--------|
| سرویس‌های محصول – Price simulation, **list of stocks in real time**, info per stock | ✅ | Stock service (list + simulated prices) |
| سرویس‌های سفارش – Order management + Matching Engine | ✅ |
| سرویس‌های تراکنش – Record in private blockchain | ✅ |
| Notification Service (Message Broker) | ✅ |
| API Gateway | ✅ |

## Ignored for this checklist (as requested)

- Reports and charts (Burndown, Test Plan docs, etc.)
- UML diagrams (deliverables, not runtime software)
- Jira/Scrum docs
- Incident postmortem *content* (templates exist)
