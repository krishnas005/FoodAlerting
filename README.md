# FoodAlert

**Never miss your favourite dish again.**

Customers ask to be emailed when a sold-out dish is back. Restaurant owners see how many people are waiting for
each dish, and restock what is wanted most.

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
