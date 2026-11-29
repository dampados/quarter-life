# quarter-life
fun

## startup (macos\windows. linux not tested)
1. git clone https://github.com/dampados/quarter-life
2. create .env file. example:
```
TORUS=true
GRID_WIDTH=100
GRID_HEIGHT=100
CELL_SIZE=8
RANDOM_DENSITY=0.5
SIM_TPS=30
# PRESET=gosper_gun_eater
# PRESET=chaos_crossfire
# PRESET=puffer
# PRESET=space_rake
```
3. go run .
4. no preset == random, choose presets from presets.go
5. add new LRE strings from lifewiki

## comments
TripleBuffer — три буфера с ролями:
front — читает рендерер;
	back  — пишет симуляция;
	spare — готовый кадр, ждёт рендерера (ready=true) либо свободен.
Свап — короткий мьютекс (наносекунды). Никаких ожиданий:
 если рендерер не успел забрать — симуляция просто перезаписывает
spare следующим тиком (frame dropping, не тормозим логику).

ReadSource — откуда симуляции читать предыдущее поколение.
Если есть непрочитанный готовый кадр — берём его (самый свежий).
Иначе — front (то, что видит рендерер).

Back — куда симуляции писать следующее поколение.
Это всегда «черновой» буфер, который никто не читает.

Publish — симуляция закончила тик: back становится готовым (spare),
a старый spare — новым back (черновиком).

Acquire — рендерер берёт самый свежий готовый кадр.
Если готового нет — возвращает текущий front (рисуем прошлый кадр снова).
