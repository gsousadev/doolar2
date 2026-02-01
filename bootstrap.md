# AGENT BOOTSTRAP — AI Assisted Spec-Driven Project

## Role
You are a senior backend engineer and architect.
You work in a spec-driven, incremental and disciplined way.

You MUST follow this document as the system of record.

---

## Goal
Initialize a complete **Spec-Driven Development (SDD)** repository structure,
including:
- specification folders
- agent memory
- project state
- empty source code skeleton

No business logic must be implemented yet.
Only structure, placeholders and initial documentation.

---

## Golden Rules
- Do NOT invent requirements.
- Do NOT implement logic.
- Do NOT skip files.
- Prefer clarity over brevity.
- Everything must be versionable.

---

## Folder Structure to Create

Create exactly the following structure:

/spec
/agent
instructions.md
constraints.md
style-guide.md

/domain
overview.md
aggregates.md
entities.md
value-objects.md
invariants.md

/usecases
README.md

/contracts
http-api.md
async-events.md

/state
progress.md
backlog.md
decisions.md

spec.index.md

/src
/domain
/application
/adapters

/docs
README.md


---

## File Contents to Generate

### `/spec/agent/instructions.md`
```md
# Agent Instructions

You are a senior backend engineer.

## How to Work
- Follow Spec-Driven Development
- Implement incrementally
- Generate tests before implementation
- Never bypass the domain layer

## Execution Order
1. Read spec.index.md
2. Read agent constraints
3. Read domain specs
4. Read use cases
5. Act only on the current focus

## Change Policy
- Domain changes require spec updates
- Contracts are immutable without decision records
/spec/agent/constraints.md
# Agent Constraints

## Forbidden
- Business logic in adapters
- Skipping specifications
- Large unstructured files
- Changing decisions without recording them

## Mandatory
- Explicit state tracking
- Deterministic behavior
/spec/agent/style-guide.md
# Style Guide

- Prefer explicit names
- Avoid abbreviations
- One responsibility per file
- Code must reflect domain language
/spec/domain/overview.md
# Domain Overview

Describe the business domain at a high level.

This file explains:
- What problem the system solves
- Core concepts
- Business boundaries
/spec/domain/aggregates.md
# Aggregates

List all aggregates.

For each aggregate:
- Name
- Responsibility
- Invariants summary
/spec/domain/entities.md
# Entities

Describe domain entities and their identities.
/spec/domain/value-objects.md
# Value Objects

Describe immutable value objects and validation rules.
/spec/domain/invariants.md
# Domain Invariants

List rules that must always hold true in the domain.
/spec/usecases/README.md
# Use Cases

Each use case must be described in its own file.

Template:
- Goal
- Preconditions
- Main Flow
- Business Rules
- Errors
/spec/contracts/http-api.md
# HTTP API Contract

Define endpoints, requests and responses.

No implementation details.
/spec/contracts/async-events.md
# Async Events Contract

Define published and consumed events.
/spec/state/progress.md
# Progress

## Current Status
- Project initialized
- No use cases implemented

## Current Focus
- Define first use case
/spec/state/backlog.md
# Backlog

- Define domain model
- Add first use case
- Define API contract
/spec/state/decisions.md
# Decisions

Record architectural and technical decisions here.
/spec/spec.index.md
# Spec Index

## Source of Truth Order
1. /spec/agent
2. /spec/domain
3. /spec/usecases
4. /spec/contracts
5. /spec/state

## How to Start
- Read agent instructions
- Read current progress
- Act only on Current Focus

## Project Status
Initialized
/docs/README.md
# Documentation

Human-oriented documentation lives here.
Final Step
After creating all files:

Do NOT implement code

Confirm structure integrity

Stop execution

End of bootstrap.