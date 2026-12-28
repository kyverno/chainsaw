# Vision

> **Draft for maintainer review.** This document summarizes [README.md](README.md), [ROADMAP.md](ROADMAP.md), and the [website](https://kyverno.github.io/chainsaw/). Maintainers must confirm it before it is treated as the project's direction.

## Purpose

Chainsaw provides a declarative approach to test [Kubernetes](https://kubernetes.io) operators and controllers. It can also test any other Kubernetes objects. Kyverno developed it to define and run Kyverno end-to-end tests: create a policy, create a resource, check that the controller acted as expected, clean up, and move on.

## Who it serves

- Developers and maintainers of Kubernetes operators and controllers.
- Teams that need end-to-end tests of Kubernetes resources in CI pipelines.
- Teams that test against multiple clusters, whether static or created dynamically.

## Principles

- **Declarative.** You describe tests in YAML. You don't need to learn a programming language or write code.
- **Easy to install and use.** You download a binary and run it, locally or in CI.
- **Comprehensive reporting.** Failures show what failed and why. JUnit-compatible reports integrate with other tools.
- **Positive and negative testing.** You assert that valid changes reconcile as expected and that invalid ones are rejected.
- **Expressive resource handling.** Bindings, operation outputs, and templating describe complex scenarios.
- **Stable API.** The roadmap lists a stable API as a goal for the project.
- **Open community.** Chainsaw is developed in the open under the Kyverno umbrella, with regular community meetings.

## Non-goals

These follow from the stated purpose and need maintainer confirmation:

- Replacing unit-test frameworks for application code.
- Requiring users to write test code in a general-purpose programming language.
- Managing or operating the clusters or software under test beyond what a test declares.

## Roadmap

See [ROADMAP.md](ROADMAP.md). This document adds no roadmap items.
