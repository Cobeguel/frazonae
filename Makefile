.PHONY: lint tidy test

lint:
	uv run ruff check .

tidy:
	uv run isort .

test:
	uv run pytest -v
