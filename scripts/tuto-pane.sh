#!/usr/bin/env bash
# Abre o Tuto numa pane dedicada no canto direito do seu gerenciador de
# terminal (herdr por padrão, tmux como fallback).
#
# Uso:
#   tuto-pane [repo]               abre numa pane à direita (~35% da largura)
#   tuto-pane --bottom [repo]      abre numa pane embaixo (~25% da altura)
#   tuto-pane --toggle [repo]      abre se não existe; fecha se existe
#   tuto-pane --close              fecha a pane do Tuto
#
# Requer o binário "tuto" no PATH (make install).
set -euo pipefail

BIN="${TUTO_BIN:-tuto}"

is_tmux() { [ -n "${TMUX:-}" ] && command -v tmux >/dev/null; }
is_herdr() { command -v herdr >/dev/null; }

# Detector do gerenciador: herdr tem prioridade; tmux é fallback.
detect_manager() {
	if is_herdr; then
		echo "herdr"
	elif is_tmux; then
		echo "tmux"
	fi
}

# find_pane imprime o pane_id da pane Tuto existente, ou nada.
find_pane() {
	if is_herdr; then
		herdr pane list 2>/dev/null | python3 -c "
import json,sys
try:
    d=json.load(sys.stdin)
    for p in d['result']['panes']:
        if p.get('label')=='Tuto':
            print(p['pane_id'])
            break
except Exception:
    pass
"
	elif is_tmux; then
		tmux display -t tuto >/dev/null 2>&1 && echo "tuto"
	fi
}

close_pane() {
	local pid
	pid=$(find_pane)
	if [ -n "$pid" ]; then
		if is_herdr; then
			herdr pane close "$pid" >/dev/null 2>&1 || true
		elif is_tmux; then
			tmux kill-pane -t tuto 2>/dev/null || true
		fi
	fi
}

open_herdr() {
	local direction="right" ratio="0.35"
	if [ "${1:-}" = "--bottom" ]; then
		direction="down"
		ratio="0.25"
		shift
	fi
	REPO="${1:-$PWD}"

	local existing pane
	existing=$(find_pane)
	if [ -n "$existing" ]; then
		herdr pane focus "$existing" >/dev/null 2>&1 || true
		return 0
	fi

	pane=$(herdr pane split --current --direction "$direction" --ratio "$ratio" --cwd "$REPO" 2>/dev/null | python3 -c "
import json,sys
try:
    print(json.load(sys.stdin)['result']['pane']['pane_id'])
except Exception:
    pass
")
	if [ -z "$pane" ]; then
		echo "tuto-pane: falhou ao dividir a pane" >&2
		return 1
	fi
	herdr pane rename "$pane" "Tuto" >/dev/null 2>&1 || true
	herdr pane run "$pane" "$BIN" "$REPO" >/dev/null 2>&1 || true
}

open_tmux() {
	local direction="h" pct="35"
	if [ "${1:-}" = "--bottom" ]; then
		direction="v"
		pct="25"
		shift
	fi
	REPO="${1:-$PWD}"

	if ! tmux display -t tuto 2>/dev/null; then
		tmux split-window -"$direction" -p "$pct" "exec $BIN \"$REPO\""
		tmux select-pane -t tuto -T "Tuto"
	fi
}

open_pane() {
	case "$(detect_manager)" in
	herdr)
		open_herdr "$@"
		;;
	tmux)
		open_tmux "$@"
		;;
	"")
		echo "tuto-pane: nenhum gerenciador de terminal detectado." >&2
		if command -v herdr >/dev/null; then
			echo "O herdr está instalado, mas fora de uma sessão herdr." >&2
		fi
		echo "Rode o Tuto manualmente: $BIN \"${1:-$PWD}\"" >&2
		exit 1
		;;
	esac
}

case "${1:-}" in
--close)
	close_pane
	exit 0
	;;
--toggle)
	shift
	if [ -n "$(find_pane)" ]; then
		close_pane
	else
		open_pane "$@"
	fi
	exit 0
	;;
esac

open_pane "$@"
