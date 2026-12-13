# HTTP Reverse Proxy Lab

A Web Programming exercise that packages an HTTP echo server behind a reverse proxy. The lab demonstrates request and response inspection, JWT verification at the gateway, header handling, and container network separation.

- **University** · Amirkabir University of Technology
- **Course** · Web Programming, Fall 2026
- **AUT Courses deadline** · 2026-11-02 23:59 Tehran time
- **Original repository** · [Web Programming coursework](https://github.com/Arvin-amh/web-programming)

## Repository structure

- The course README covers HTTP concepts and the corresponding hands-on questions.
- The exercise files contain the gateway, isolated upstream service, Compose configuration, and tests for validation and proxy behavior.
- The Git history follows the HTTP exercise directory in the original repository.

## Reproduce the lab

Use Docker and Docker Compose on a local development machine. Follow the setup and testing instructions in the exercise documentation. Use sample credentials and requests, and verify that the private upstream is reachable through the gateway while remaining unavailable as a host-exposed service.
