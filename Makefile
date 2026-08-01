.PHONY: build run install test lint fmt pane pane-close deps clean

BINARY := tuto

build:
	go build -trimpath -o bin/$(BINARY) ./cmd/tuto

run: build
	./bin/$(BINARY) --repo .

# Instala o binário e o script de pane em ~/.local/bin (já no PATH).
install: build
	install -Dm755 bin/$(BINARY) "$(HOME)/.local/bin/$(BINARY)"
	install -Dm755 scripts/tuto-pane.sh "$(HOME)/.local/bin/tuto-pane"

# Instala o tmux como fallback de pane (opcional; herdr já cobre).
# Requer sudo. Ignore se você usa apenas o herdr.
deps:
	@if command -v tmux >/dev/null 2>&1; then \
		echo "tmux já instalado"; \
	elif command -v herdr >/dev/null 2>&1; then \
		echo "herdr presente — tmux desnecessário (tuto-pane usa herdr)"; \
	else \
		echo "Instale o tmux (sudo): pacman -S tmux | apt-get install tmux"; \
	fi

test:
	go test -race -shuffle=on -count=1 ./...

lint:
	gofumpt -l . | (! grep .) && golangci-lint run --timeout 5m ./... && nilaway ./...

fmt:
	gofumpt -w . && goimports -w -local tuto .

# Abre o Tuto numa pane no canto direito (herdr ou tmux).
pane: install
	tuto-pane "$(shell pwd)"

# Fecha a pane do Tuto.
pane-close:
	tuto-pane --close

clean:
	rm -rf bin
