# CLAUDE.md — Project Standards

> This file defines the quality standards and architectural expectations for this project.
> Claude Code loads this automatically as context for every session.

---

## Best Practices

- Validate all inputs at every entry point (controllers, services, DTOs)
- Handle exceptions explicitly — never swallow errors silently
- Use intuitive, descriptive names for classes, methods, and variables
- Apply OOP principles: encapsulation, inheritance, and polymorphism where appropriate

---

## SOLID Principles

- **S** — Single Responsibility: each class/module does one thing only
- **O** — Open/Closed: open for extension, closed for modification
- **L** — Liskov Substitution: subtypes must be substitutable for their base types
- **I** — Interface Segregation: prefer small, focused interfaces over large ones
- **D** — Dependency Inversion: depend on abstractions, not concrete implementations; inject all dependencies

---

## Design Patterns

- Apply one or more patterns to solve the core problem (e.g. Strategy, Observer, Factory, Chain of Responsibility)
- The notification system must use a pattern that allows selecting the right channel dynamically
- Document which patterns are used and why in code comments or README

---

## Architecture

Layered structure, strictly separated:

```
Routes → Controllers → Services → Repositories
```

- **Routes**: only define endpoints and wire to controllers
- **Controllers**: handle HTTP, delegate logic to services
- **Services**: contain all business logic
- **Repositories**: handle all data access, no business logic
- **DTOs**: used for data transfer between layers
- **Interfaces**: define contracts for services and repositories
- Structure must be scalable — new requirements should require minimal changes

### Suggested Folder Structure

```
src/
├── routes/
├── controllers/
├── services/
├── repositories/
├── dtos/
├── interfaces/
├── models/
├── config/
└── tests/
```

---

## Unit Testing

- Write unit tests for **every service** and **every function**
- Cover multiple scenarios per function:
  - Happy path
  - Edge cases
  - Invalid inputs
  - Exception/error scenarios
- Mock all external dependencies (DB, external APIs, notification channels)

---

## Database

- **Migrations**: all schema changes via migrations, never manual
- **Seeders**: all catalogs and reference data loaded via seeders
- **Foreign keys**: enforce relational integrity at DB level
- **Indexing**: index all foreign keys and frequently queried fields
- **Data types**: use the most appropriate and precise type/length for each column
- Loading all catalogs into the database via seeders is a plus

---

## Challenge Requirements

- All functional requirements must be fully implemented
- Queries and search methods must be performant (use indexes, avoid N+1)
- Notification dispatch must be fault-tolerant:
  - Retry on failure
  - Log failures without crashing the application
- Architecture must make it easy to add new notification channels with minimal changes