# UML Diagrams (Mermaid) — SE_PRJCT.pdf Section 3

All diagrams required by the project PDF (بخش سوم: معماری، مدل‌سازی و نمودارهای سیستم), in Mermaid format.

---

## 1. Use Case Diagram (نمودار موارد کاربرد)

**Required use cases:** جستجوی سهام، ثبت سفارش خرید و فروش، نمایش سبد سهام

```mermaid
flowchart LR
  subgraph actors[" "]
    User((کاربر\nUser))
  end

  subgraph system["سامانه کارگزاری بورس آنلاین"]
    UC1[جستجوی سهام\nSearch Stocks]
    UC2[ثبت سفارش خرید و فروش\nPlace Buy/Sell Order]
    UC3[نمایش سبد سهام\nView Portfolio]
  end

  User --> UC1
  User --> UC2
  User --> UC3
```

**Alternative (closer to UML use-case style):**

```mermaid
flowchart TB
  User((User\nکاربر))

  subgraph System["Stock Brokerage System"]
    direction TB
    UC1["«use case»\nجستجوی سهام\n(Search Stocks)"]
    UC2["«use case»\nثبت سفارش خرید و فروش\n(Place Buy/Sell Order)"]
    UC3["«use case»\nنمایش سبد سهام\n(View Portfolio)"]
  end

  User --- UC1
  User --- UC2
  User --- UC3
```

---

## 2. Class Diagram (نمودار کلاس‌ها)

**Required classes:** Stock, User, Order, Transaction, Portfolio, Blockchain Ledger, Notification

```mermaid
classDiagram
  class Stock {
    +string Symbol
    +string Name
    +float Price
    +datetime Date
    +float AvailableQuantity
    +GetPrice()
    +UpdatePrice()
  }

  class User {
    +string ID
    +string WalletAddress
    +string Email
    +datetime CreatedAt
    +Login()
    +GetPortfolio()
  }

  class Order {
    +string OrderID
    +string UserID
    +string Symbol
    +string Side
    +string Type
    +float Quantity
    +float Price
    +int Status
    +Submit()
    +Cancel()
  }

  class Transaction {
    +string TradeID
    +string Symbol
    +string BuyerUserID
    +string SellerUserID
    +float Quantity
    +float Price
    +datetime Timestamp
    +Record()
  }

  class Portfolio {
    +string UserID
    +list~Position~ Positions
    +GetPositions()
    +GetQuantity(symbol)
  }

  class BlockchainLedger {
    +string BlockID
    +string PreviousHash
    +Record Record
    +Append()
    +GetChain()
    +VerifyChain()
  }

  class Notification {
    +string UserID
    +string Message
    +string Type
    +datetime Timestamp
    +Send()
    +Subscribe()
  }

  User "1" --> "*" Order : places
  User "1" --> "1" Portfolio : has
  Order "*" --> "*" Transaction : results in
  Transaction "*" --> "1" BlockchainLedger : stored in
  Order "*" --> "*" Notification : triggers
  Stock "1" --> "*" Order : traded
```

---

## 3. Sequence Diagram — Order Placement to Blockchain (فرآیند ثبت سفارش تا ثبت در بلاکچین)

```mermaid
sequenceDiagram
  actor User
  participant Client
  participant APIGateway
  participant OrderService
  participant MatchingEngine
  participant NATS
  participant Blockchain

  User->>Client: Place order (buy/sell)
  Client->>APIGateway: POST /order
  APIGateway->>OrderService: POST /order

  alt Sell order
    OrderService->>Blockchain: GET /portfolio?user_id=
    Blockchain-->>OrderService: positions
    OrderService-->>OrderService: Check position >= quantity
  end

  OrderService->>MatchingEngine: POST /submit
  MatchingEngine-->>OrderService: accepted, fills

  loop For each fill
    OrderService->>NATS: Publish trades.matched
    NATS->>Blockchain: (consumer) Append to ledger
    Blockchain-->>Blockchain: New block
  end

  OrderService-->>APIGateway: order + fills
  APIGateway-->>Client: response
  Client-->>User: Order confirmed
```

---

## 4. Sequence Diagram — Order Status Notification via Socket (اعلان وضعیت سفارش از طریق سوکت)

```mermaid
sequenceDiagram
  participant MatchingEngine
  participant OrderService
  participant NATS
  participant NotificationService
  participant WebSocket
  participant Client

  MatchingEngine-->>OrderService: Fill response
  OrderService->>NATS: Publish trades.matched
  NATS->>NotificationService: trades.matched message

  NotificationService->>NotificationService: Map to connected clients
  NotificationService->>WebSocket: Push trade update (JSON)
  WebSocket->>Client: Real-time trade notification

  Note over Client,WebSocket: Socket programming for instant order/trade status
```

---

## 5. Activity Diagram — Order Flow (ثبت، تایید، تطبیق، بلاکچین، اطلاع‌رسانی)

```mermaid
flowchart TB
  Start([User submits order]) --> Validate[Validate order]
  Validate --> SellCheck{Side = Sell?}
  SellCheck -->|Yes| CheckPortfolio[Check portfolio position]
  CheckPortfolio --> Insufficient{Enough position?}
  Insufficient -->|No| Reject1[Return 400 Insufficient position]
  Insufficient -->|Yes| Submit
  SellCheck -->|No| Submit[Submit to Matching Engine]

  Submit --> Accepted{Accepted?}
  Accepted -->|No| Reject2[Return reject reason]
  Accepted -->|Yes| Match[Match order / generate fills]

  Match --> PublishNATS[Publish fills to NATS]
  PublishNATS --> Ledger[Blockchain: append to ledger]
  Ledger --> Notify[Notification: push to client via WebSocket]
  Notify --> End([End])
  Reject1 --> End
  Reject2 --> End
```

---

## 6. Activity Diagram — Order Status Notification (فرآیند ارسال اعلان وضعیت سفارش)

```mermaid
flowchart LR
  A([Order matched]) --> B[Order service publishes to NATS]
  B --> C[Notification service consumes]
  C --> D[Resolve subscribed clients]
  D --> E[Push via WebSocket]
  E --> F([Client receives real-time update])
```

---

## 7. Component Diagram (نمودار کامپوننت)

**Required:** User Management, Order Management, Blockchain, Notification, API Gateway

```mermaid
flowchart TB
  subgraph Clients["Clients"]
    WebApp[Web Application]
  end

  subgraph Gateway["API Gateway (درگاه API)"]
    API[HTTP Reverse Proxy]
  end

  subgraph Services["Microservices"]
    UserMgmt[User Management Service\nثبت‌نام و ورود]
    OrderMgmt[Order Management Service\nثبت، تطبیق، پردازش سفارش]
    StockSvc[Stock Service\nلیست و قیمت سهام]
    Matching[Matching Engine\nتطبیق سفارش]
    BlockchainSvc[Blockchain Service\nثبت تراکنش، دفتر کل]
    NotifySvc[Notification Service\nاعلان‌های لحظه‌ای]
  end

  subgraph Data["Data / Messaging"]
    NATS[(NATS Message Broker)]
    Ledger[(Private Ledger)]
  end

  WebApp --> API
  API --> UserMgmt
  API --> OrderMgmt
  API --> StockSvc
  API --> Matching
  API --> BlockchainSvc
  API --> NotifySvc

  OrderMgmt --> Matching
  OrderMgmt --> NATS
  OrderMgmt --> BlockchainSvc
  BlockchainSvc --> Ledger
  NATS --> BlockchainSvc
  NATS --> NotifySvc
  NotifySvc --> WebApp
```

---

## 8. Deployment Diagram (نمودار استقرار)

**Required:** Server clusters, distributed systems, Kubernetes, Prometheus, Grafana, smart contract on blockchain

```mermaid
flowchart TB
  subgraph Internet["Internet"]
    Users[Users]
  end

  subgraph K8s["Kubernetes Cluster"]
    subgraph Ingress["Ingress"]
      GW[API Gateway]
    end

    subgraph Pods["Microservice Pods"]
      UserPod[user-service]
      OrderPod[order-service]
      StockPod[stock-service]
      MatchPod[matching-engine]
      ChainPod[blockchain-service]
      NotifyPod[notification-service]
    end

    subgraph Monitoring["Monitoring Stack"]
      Prometheus[Prometheus]
      Grafana[Grafana]
    end
  end

  subgraph MessageBroker["Message Broker"]
    NATS[NATS Cluster]
  end

  subgraph BlockchainLayer["Blockchain Layer (Private)"]
    LedgerNode[Ledger / Chain]
    Contract[Smart Contract\nERC20/ERC1155 - optional]
  end

  Users --> GW
  GW --> UserPod
  GW --> OrderPod
  GW --> StockPod
  GW --> MatchPod
  GW --> ChainPod
  GW --> NotifyPod

  OrderPod --> MatchPod
  OrderPod --> NATS
  ChainPod --> NATS
  NotifyPod --> NATS
  ChainPod --> LedgerNode
  LedgerNode -.-> Contract

  Prometheus --> UserPod
  Prometheus --> OrderPod
  Prometheus --> StockPod
  Prometheus --> MatchPod
  Prometheus --> ChainPod
  Prometheus --> NotifyPod
  Grafana --> Prometheus
```

---

## 9. Infrastructure as Code (امتیازی) — Terraform

**Required:** Terraform or equivalent for infrastructure definition (PDF section 3.7)

```mermaid
flowchart LR
  subgraph Code["Terraform (IaC)"]
    TF[.tf files]
  end

  subgraph Providers["Providers"]
    Cloud[Cloud Provider]
    K8s[Kubernetes]
  end

  subgraph Infra["Deployed Infrastructure"]
    VPC[VPC / Network]
    K8sCluster[K8s Cluster]
    DB[(Database)]
    NATS[NATS]
  end

  TF --> Cloud
  TF --> K8s
  Cloud --> VPC
  Cloud --> K8sCluster
  Cloud --> DB
  K8s --> K8sCluster
```

*Actual Terraform definitions are in the project under `terraform/` (e.g. `main.tf`).*

---

## 10. Burndown Chart (بخش چهارم — اسکرام)

**Required:** Burndown Chart for sprint progress (میزان پیشرفت کار در هر اسپرینت)

```mermaid
xychart-beta
  title "Sprint Burndown Chart (نمونه)"
  x-axis [Day 1, Day 2, Day 3, Day 4, Day 5, Day 6, Day 7, Day 8, Day 9, Day 10]
  y-axis "Remaining work (Story Points)" 0 --> 50
  line [45, 40, 35, 30, 28, 22, 18, 12, 6, 0]
  line "Ideal" [40, 36, 32, 28, 24, 20, 16, 12, 8, 4]
```

*In practice, use Jira or a spreadsheet to generate burndown from real sprint data.*

---

## Exporting to PDF

- Use [Mermaid Live Editor](https://mermaid.live) or VS Code Mermaid extension to render and export each diagram to PNG/SVG.
- For PDF: render each block to image, then combine into a single PDF, or use a tool that supports Mermaid → PDF (e.g. Pandoc with mermaid-filter).
