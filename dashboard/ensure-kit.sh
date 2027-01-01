#!/bin/sh
# Кит дашборда: dashboard/kit должен совпадать с origin/main.
# Нет каталога и не скачать — выход 1.
# Каталог есть, но свежесть не проверить — предупреждение и выход 0.

here=$(CDPATH= cd -- "$(dirname "$0")" && pwd) || exit 1
cd "$here/.." || exit 1

kit="dashboard/kit"
url="https://gitlab.com/fuckyouryan/kit.git"

if [ ! -d "$kit/.git" ]; then
	echo "кит: скачиваю $url" >&2
	err=$(git clone --depth 1 "$url" "$kit" 2>&1) || {
		echo "кит: не удалось скачать $url, а $kit нет ($err)" >&2
		exit 1
	}
	exit 0
fi

before=$(git -C "$kit" rev-parse HEAD 2>/dev/null || echo "")
err=$(git -C "$kit" fetch --depth 1 origin main 2>&1) || {
	echo "кит: не удалось проверить актуальность ($err), используется имеющаяся копия" >&2
	exit 0
}
err=$(git -C "$kit" reset --hard origin/main 2>&1) || {
	echo "кит: не удалось переключиться на origin/main ($err), используется имеющаяся копия" >&2
	exit 0
}
after=$(git -C "$kit" rev-parse HEAD 2>/dev/null || echo "")
if [ -n "$before" ] && [ -n "$after" ] && [ "$before" != "$after" ]; then
	echo "кит: обновлён до $after" >&2
fi
exit 0
