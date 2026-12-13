# HTTP Reverse Proxy Lab

An HTTP development lab that packages an HTTP echo server behind a reverse proxy. The lab demonstrates request and response inspection, JWT verification at the gateway, header handling, and container network separation.

- **Original repository** · [Web Programming coursework](https://github.com/Arvin-amh/web-programming)

## What it does

- Accepts authenticated requests at a Go gateway and forwards permitted traffic to a private HTTP echo service.
- Verifies JWTs and documents how headers, status codes, and request bodies behave at the gateway and upstream.
- Uses a private Compose network for the upstream and includes unit tests and a local smoke-test script.

## Repository structure

- The exercise notes in `EXERCISE.md` covers HTTP concepts and the corresponding hands-on questions.
- The exercise files contain the gateway, isolated upstream service, Compose configuration, and tests for validation and proxy behavior.
- The Git history follows the HTTP exercise directory in the original repository.

## Reproduce the lab

Use Docker and Docker Compose on a local development machine. Follow the setup and testing instructions in the exercise documentation. Use sample credentials and requests, and verify that the private upstream is reachable through the gateway while remaining unavailable as a host-exposed service.
