RPS ?= 1000
DURATION ?= 60s
ORDER_HOST ?= localhost:9090
up:
	docker-compose up -d

down:
	docker-compose down

build:
	docker-compose build

install-deps:
	brew install ghz

load-test:
	ghz \
		--proto ./orders/docs/proto/orders.proto \
		--call orders.OrderService.CreateOrder \
		--data '{"customer_id": "{{newUUID}}", "items": [{"item_id": 1, "quantity": 1, "price": {"amount": 29.99, "currency": "USD"}}]}' \
		--rps $(RPS) \
		--duration $(DURATION) \
		--insecure \
		--format html \
		--output load-test-report.html \
		$(ORDER_HOST)
