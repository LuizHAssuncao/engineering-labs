# Engineering Labs

Independent exercises for practising engineering judgment. Investigate a live service, compare designs, build a component or measure a trade-off. Each directory contains its own brief, dependencies, tools and definition of done. Start with the brief. Keep your experiments and conclusions in a private copy.

## Catalog

| ID | Title | Format | Difficulty | Time | Prerequisites |
| --- | --- | --- | --- | --- | --- |
| [`001-last-collection`](exercises/001-last-collection/) | Last Collection | On-call investigation | Advanced | 60–120 min | Go, SQL, terminal, Docker Compose v2.24+ with BuildKit, GNU Make |

## Run a lab

Use a local checkout or a GitHub Codespace with the tools in the catalog. The first lab builds Go and PostgreSQL in containers. Initial builds need network access to public package registries. No service account or paid backend is required.

```sh
cd exercises/001-last-collection
make start
make test
make normal
make rush
```

The [brief](exercises/001-last-collection/README.md) explains what should pass and what to expect from `make verify`. For this lab, `make stop` keeps the data and `make reset` discards the lab database and starts it again. The source stays as edited.

## Keep learning

- [Save an attempt or repeat a lab](docs/attempts.md) without changing the starting checkout. An optional [learning record](templates/learning-record.md) can help you spot recurring gaps.
- [Author a lab](docs/authoring.md) using the [starter brief](templates/exercise/README.md) or the reusable agent prompt. [AGENTS.md](AGENTS.md) is the maintenance guide.
- Private materials are indexed by exercise ID and edition, outside this Git repository. Getting help is optional. [Access instructions](docs/attempts.md#when-you-want-help) keep the first hint separate from the debrief.
