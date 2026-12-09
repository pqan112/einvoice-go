# einvoice-go

Learning project: rebuild the eInvoice system (NestJS version at `../einvoice`, Spring Boot version at `../einvoice-spring-boot`) as Go microservices.
Invoice lifecycle `CREATED → SENT → PAID`: PDF, Cloudinary, Stripe Checkout, Kafka mail, Stripe webhook.

- Progress and roadmap: [docs/PLAN.md](docs/PLAN.md)
- Lesson notes: [docs/lessons/](docs/lessons/), topic knowledge: [docs/go/](docs/go/)
- AI workflow: [CLAUDE.md](CLAUDE.md)

## Requirements

- Go (latest stable): `winget install GoLang.Go`
- Docker
- `golangci-lint` (v2) and `gofumpt`: see [docs/setup/windows-dev-environment.md](docs/setup/windows-dev-environment.md)
- Python 3.13 + uv (only for graphify and git hooks): `uv venv .venv --python 3.13 && uv pip install --python .venv/Scripts/python.exe -r requirements.txt`
