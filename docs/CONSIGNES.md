# Brief requirements

## Summary

We have a web application written in Go that talks to a MongoDB database (version 7.0). The application is not containerized yet: your job is to containerize it and deploy it locally with the right tools.

The containers must be able to communicate with each other inside a private network, and the data must be persisted, for example after a host reboot or an update.

It must be possible to update the application and redeploy the container(s) in the simplest way possible.

No secret may be left in cleartext in the git repository.

## Note

This is a brief for validating a level 3 module. As a consequence, no other information will be given. You must rely on the knowledge acquired over the past months, be able to read the documentation when needed, and do the right research on the internet.

Do your best work: write your finest scripts and Makefile, name containers and variables properly, reuse what you built over the past weeks. Take the opportunity to review the fundamentals of containers (isolation, networking, storage, images, build, and so on). Remember the good practices of container management.

## Out of scope

- Deployment on a Kubernetes-like platform
- Continuous Integration and Continuous Deployment (CI/CD)
- Multi-environment setups
- Infrastructure as Code (IaC)
- Observability
- High availability, redundancy, load balancing, replication, and so on
