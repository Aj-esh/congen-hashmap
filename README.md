# Depot

A high-performance warehouse inventory management system built in Go. Designed for food/FMCG warehouses with batch tracking, expiry date management, and FEFO (First Expire First Out) picking.

## Features

- **Batch-aware inventory** — Track manufacturer batch numbers and expiry dates per stock location
- **Hierarchical locations** — Single denormalized table for fast "All racks in Zone A" queries
- **FEFO picking** — Automatic expiry-based picking logic for perishables
- **Transaction audit log** — Every stock movement recorded with user and reference ID
- **Fast expiry queries** — Indexed expiry_date for rapid lookups of stock expiring soon
- **RESTful API** — Gin-based HTTP API with structured JSON responses

## Tech Stack

- **Go 1.25** — Backend runtime
- **Gin** — HTTP router and middleware
- **GORM** — ORM with PostgreSQL driver
- **PostgreSQL 16** — Relational database
- **pgx** — High-performance Postgres driver (via GORM)

## Quick Start

### Prerequisites

- Go 1.25+
- PostgreSQL 16+
- Git