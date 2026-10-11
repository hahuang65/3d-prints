# Use one Go service with SQLite for Print Next

The repository had no web application stack when the household needed a small synchronized print queue on Fly.io.

Build Print Next as one Go service with server-rendered HTML, minimal browser JavaScript, and SQLite on a persistent Fly Volume.
This keeps deployment and operation small while still supporting source-specific search connectors and a responsive progressive web application.

## Considered options

A separate browser application and API would provide a richer client architecture but would add a second build and deployment boundary for a small family application.
A larger full-stack framework would provide more built-in features but would add conventions and dependencies that this application does not need.

## Consequences

The service can ship as one application image and keep its state in one local database.
The application is intentionally limited to one Fly.io machine because SQLite on one attached volume is not a multi-machine data store.
Interactive behavior such as touch reordering still requires focused browser JavaScript.
