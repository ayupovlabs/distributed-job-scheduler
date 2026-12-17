# Distributed Job Scheduler

Distributed Job Scheduler is a distributed task execution
system written in Go.

## Architecture

The system consists of three independent components:

- API — accepts requests and manages tasks.
- Scheduler — manages task scheduling.
- Worker — executes tasks.

## Infrastructure

- Go
- PostgreSQL
- Docker
