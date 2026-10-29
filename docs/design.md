# Service Architecture

| Service | Port | Database |
|---|---:|---|
| Gateway | 8080 | None |
| User | 8081 | user_db |
| Campaign | 8082 | campaign_db |
| Order | 8083 | order_db |
| Payment | 8084 | payment_db |
| Notification | 8085 | notification_db |

## Event-Driven Architecture

Services communicate asynchronously using NATS events.

| Event | Publisher | Consumer | Purpose |
|---|---|---|---|
| `campaign.created` | Campaign | Order | Create a campaign snapshot |
| `participant.joined` | Order | Payment, Notification | Request payment reservation and notify the user |
| `campaign.threshold_reached` | Order | Campaign | Notify that the minimum participant threshold has been reached |
| `campaign.activated` | Campaign | Payment, Notification | Capture reserved payments and notify participants |
| `campaign.expired` | Campaign | Payment, Notification | Refund payments and notify participants |
| `payment.captured` | Payment | Notification | Notify that payment was captured |
| `payment.refunded` | Payment | Notification | Notify that payment was refunded |

## Main Workflow

1. A user joins a campaign.
2. Order creates a participation record.
3. Order publishes `participant.joined`.
4. Payment reserves the required amount.
5. When the minimum participant threshold is reached, Order publishes `campaign.threshold_reached`.
6. Campaign activates the campaign and publishes `campaign.activated`.
7. Payment captures reserved payments, and Notification informs participants.
8. If the campaign expires without reaching the minimum, Campaign publishes `campaign.expired`.
9. Payment refunds reserved payments, and Notification informs participants.

## Important Notes

- Each service owns its own database.
- Services must not directly access another service's database.
- Event consumers must handle duplicate messages safely.
- Payment operations must be idempotent.