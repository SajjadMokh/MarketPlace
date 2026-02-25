🛒 MarketPlace – Production-Like Marketplace Backend (Go)

A production-oriented marketplace project built to demonstrate real-world backend engineering concepts such as authentication flows, caching, messaging, and observability.

🚀 Overview

MarketPlace is a second-hand goods marketplace where users can authenticate using OTP, publish listings, search products efficiently, and interact with a production-like backend system.

This project is designed as a technical showcase, not a full commercial product.

✨ Features
🔐 Authentication

OTP-based login using Iranian mobile numbers

OTP stored temporarily in Redis

JWT access token signed with RSA256

Refresh token support

Middleware-based route protection

🧾 Marketplace

User dashboard

Create product listings:

Title

Price

City

Description

Images

Browse public listings

Cached product list page using Redis

🔍 Search

PostgreSQL as the main database

MongoDB used for fast product search

Demonstrates polyglot persistence

📦 Messaging

Kafka for asynchronous processing

Simple producer / consumer implementation

🧠 Architecture

Modular Monolith

Domain-based modules

Global handler pattern

Focused on system behavior and observability rather than strict Clean Architecture

📊 Observability
Logging

Structured logging with Zap

Logs shipped to ELK Stack

Visualized using Kibana

Monitoring

Prometheus metrics

Grafana dashboards

Custom metrics:

Login attempts (success / failure)

HTTP request duration

Database call count

🧰 Tech Stack

Backend

Go

REST API

JWT (RSA256)

Databases

PostgreSQL

MongoDB

Redis

Messaging

Kafka

Observability

Zap

ELK Stack

Prometheus

Grafana

Frontend

HTML

CSS

Vanilla JavaScript (Fetch API)

Infrastructure

Docker Compose

🐳 Running the Project
docker-compose up

Dockerfile is not included yet.

🧪 Testing

Automated tests are not implemented.

Reason:

Focus on system design and observability

Global handler pattern reduces test isolation

Test-friendly structure planned for future updates

🎯 Project Goals

Demonstrate real-world backend patterns

Showcase observability and infrastructure setup

Practice scalable system design concepts

🚀 Future Improvements

Add Dockerfile

Add unit & integration tests

Add gRPC for internal services

Integrate real SMS provider

Improve frontend UI

👨‍💻 Author

Built with ❤️ using Go to showcase backend engineering skills.
