.PHONY: install run test lint type-check docker-build

APP := ernestas-service
IMAGE := $(APP):latest
PORT := 8080

install:
	pip install -r requirements-dev.txt

run:
	uvicorn app:app --host 0.0.0.0 --port $(PORT) --reload

test:
	pytest tests/ -v

lint:
	ruff check .

type-check:
	mypy app.py

docker-build:
	docker build -t $(IMAGE) .

docker-run: docker-build
	docker run -p $(PORT):$(PORT) $(IMAGE)
