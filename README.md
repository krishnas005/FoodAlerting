# FoodAlert

**Never miss your favourite dish again.**

On food delivery apps, a favourite dish is often sold out, and the only way to know when it is back is to
keep checking. Restaurants, in turn, can't tell how many customers are waiting for it.

FoodAlert helps both sides:

- **Customers** browse restaurants and menus, and tap **Notify me when available** on a sold-out dish. When
  the restaurant restocks it, they get an email.
- **Restaurant owners** manage their menu and see how many people are waiting for each sold-out dish, so
  they know what to restock first.

## How it works

1. The owner restocks a dish. The API updates the database, saves a restock event in the same transaction,
   and responds right away.
2. A background worker publishes that event to **Kafka**.
3. The worker consumes it and creates an email job for each waiting customer.
4. It sends the emails through Resend, retrying if one fails.

Sending emails never slows down the owner, and a restock event isn't lost if Kafka is down.

## Features

- **Customers:** search restaurants and dishes, sort and filter a menu, set and cancel one-time alerts, see history.
- **Owners:** manage one restaurant and its menu, mark dishes in or out of stock, see demand per dish, preview
  the page customers see.

## Tech stack

| Area | Technology |
|---|---|
| Backend | Go |
| Database | PostgreSQL |
| Caching | Redis |
| Messaging | Apache Kafka |
| Email | Resend |
| Authentication | JWT with refresh tokens, bcrypt |
| Frontend | React, TypeScript, Vite, Material UI, React Router, Axios |
| Local setup | Docker Compose |

## Demo

![Demo: a customer sets an alert, the owner restocks, the customer is notified](docs/demo.gif)

[Download as video](docs/demo.mp4)

## Screenshots

### Customer

| Browse restaurants | Set an alert on a sold-out dish |
|---|---|
| ![Restaurant list](docs/screenshots/restaurants.jpg) | ![Restaurant menu](docs/screenshots/restaurant-menu.jpg) |

**Alert history** shows what was emailed.

![My alerts](docs/screenshots/my-alerts.jpg)

### Restaurant owner

| Dashboard | Demand: who to restock first |
|---|---|
| ![Owner dashboard](docs/screenshots/owner-dashboard.jpg) | ![Customer demand](docs/screenshots/owner-demand.jpg) |

**Menu management**, with the number of waiting customers on each sold-out dish.

![Owner menu](docs/screenshots/owner-menu.jpg)
