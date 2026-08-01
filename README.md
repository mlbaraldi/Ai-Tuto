# 🐢 Tuto

Um tutor de código que vive no terminal. O Tuto observa um repositório em
tempo real e, ao detectar mudanças, consulta um LLM e mostra dicas de boas
práticas, segurança, performance, correção de bugs e arquitetura.

A ideia é ser como a tartaruga 🐢. Nem sempre queremos rapidez. Às vezes queremos as rédeas
de volta às mãos para aprender de forma acelerada. O Tuto faz isso. A cada momento, a cada
salvamento sem atrapalhar o fluxo — e, quando você menos espera, deixa uma dica
valiosa no canto da tela.

Pensado para rodar numa pane dedicada do seu gerenciador de terminal
(**herdr** ou **tmux**): deixe-o no canto enquanto programa.

## Como funciona

1. Observa o repositório com **fsnotify** (reação a salvamentos) + **polling**
   a cada 30s como fallback (editores e operações git que burlam inotify).
   Apenas **arquivos de código** são observados (Go, TypeScript, JavaScript,
   Python, Rust, C/C++, Java, etc.) — arquivos de dados/config/documentação
   (json, yaml, toml, markdown) e **arquivos ou pastas ocultas** (que começam
   com `.`) são ignorados.
2. Cada mudança passa por um **debounce de 5s** (evita spam ao salvar várias
   vezes seguidas).
3. Ao detectar uma mudança, lê o arquivo + o `git diff` + o **README do
   projeto** (contexto), detecta a linguagem e envia tudo para um LLM
   **OpenAI-compatible**.
4. A resposta estruturada (categoria + resumo + detalhe) é exibida na TUI.
5. Uma segunda chamada ao LLM **julga a pertinência** das dicas do `tuto.md`
   (removendo as que não se aplicam mais) e reescreve o arquivo na raiz do
   repositório — que fica versionável junto com o código.

## Requisitos

- Go 1.26+
- Um provider LLM OpenAI-compatible com chave. Por padrão o Tuto usa o
  provider **opencode-go** (`https://opencode.ai/zen/go/v1`), lendo a chave de
  `~/.local/share/opencode/auth.json`.
- **herdr** ou **tmux** para o atalho de pane (opcional — o Tuto roda em
  qualquer terminal).

## Instalação

```bash
make install        # instala bin/tuto e tuto-pane em ~/.local/bin
```

Depois disso, `tuto` e `tuto-pane` ficam disponíveis no PATH.

## Uso

```bash
# Observa o diretório atual
tuto

# Observa um repositório específico
tuto /caminho/do/repo

# Analisa um arquivo e imprime a dica (sem TUI)
tuto /caminho/do/repo --file caminho/arquivo.go

# Overrides de config
tuto --repo /x --model qwen3.7-max --lang en-US --debounce 2s
```

### Na pane do herdr (ou tmux)

```bash
make pane           # abre o Tuto numa pane à direita (35% da largura)
tuto-pane /caminho/do/repo      # idem, para outro repo
tuto-pane --bottom              # pane embaixo (25% da altura)
tuto-pane --toggle              # abre se não existe; fecha se existe
tuto-pane --close               # fecha a pane do Tuto
```

O `tuto-pane` detecta automaticamente o herdr (seu gerenciador padrão) e usa o
tmux como fallback. Se já existir uma pane do Tuto, ele foca nela em vez de
duplicar.

### Atalho no herdr

Adicione ao `~/.config/herdr/config.toml` (já configurado neste setup):

```toml
[[keys.command]]
key = "prefix+alt+t"
type = "shell"
command = "tuto-pane --toggle"
```

Pressione `prefix+alt+t` (prefix padrão é `ctrl+b`) para **abrir/fechar** o Tuto
na pane dedicada. Após editar o config, recarregue com:
`herdr server reload-config`.

### tmux (fallback opcional)

O `tuto-pane` usa o herdr por padrão. O tmux só é necessário se você não usar
o herdr. Como você usa o herdr, **não precisa instalar nada** — o `make deps`
apenas informa isso:

```bash
make deps
```

Se um dia precisar do fallback tmux (fora do herdr):
`sudo pacman -S --noconfirm tmux` (ou `apt-get install -y tmux`).

### Atalhos

| Tecla | Ação |
|---|---|
| `r` | pede uma dica sobre o último arquivo modificado |
| `j` / `k` | navegar entre dicas |
| `d` | reanalisar a dica selecionada |
| `p` | pausar/retomar a observação automática |
| `c` | limpar a lista de dicas |
| `?` | ajuda |
| `q` | sair |

## Configuração

Arquivo em `~/.config/tuto/config.toml` (veja `config.example.toml`):

```toml
repo = "/home/voce/dev/meu-projeto"
model = "deepseek-v4-flash"
language = "pt-BR"
poll_interval = "30s"
debounce = "5s"
tip_types = ["seguranca", "performance", "bug"]
tuto_file = "tuto.md"   # arquivo de dicas na raiz (vazio = desabilitado)
readme = true           # envia o README como contexto
```

Precedência: **defaults < arquivo < env < flags CLI**.

Variáveis de ambiente: `TUTO_API_KEY`, `TUTO_MODEL`, `TUTO_BASE_URL`,
`TUTO_LANGUAGE`, `TUTO_TUTO_FILE`, `TUTO_README`.

## Estrutura

```
cmd/tuto/             entrypoint (≤ 50 LOC)
internal/cmd/         cobra root + wiring watcher/llm/ui
internal/config/      TOML + env + flags + resolução da chave API
internal/llm/         cliente OpenAI-compatible + prompts + parse
internal/analyzer/    arquivo, git diff, detecção de linguagem, README
internal/tutofile/    manutenção do tuto.md (julgamento de pertinência)
internal/watcher/     fsnotify + polling + debounce + filtros
internal/ui/          Bubble Tea v2 (model/view/keys)
internal/types/       tipos de domínio compartilhados
scripts/tuto-pane.sh  atalho de pane (herdr/tmux)
```
