

# ── Orloj ────────────────────────────────────────────────────────────────────

up: ## Start Orloj (Postgres + orlojd)
	docker compose up -d

down: ## Stop Orloj
	docker compose down

logs: ## Tail Orloj logs
	docker compose logs -f orlojd