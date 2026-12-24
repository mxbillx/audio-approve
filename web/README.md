# audio-approve-web

Фронт AudioApprove: Next.js 16 (App Router), TypeScript, Tailwind 4.
Сейчас здесь только лендинг: `app/page.tsx` собирает секции из `features/landing/components`.

## Разработка

На машине нет Node, поэтому dev-сервер крутится в Docker. Зависимости и кэш лежат
в томах `audio-approve-web-node-modules` и `audio-approve-web-next`, в репозитории их нет.
Запускать из этой папки:

```sh
docker volume create audio-approve-web-node-modules
docker volume create audio-approve-web-next
docker run -d --name audio-approve-web -p 3000:3000 \
  -v "$PWD:/app" \
  -v audio-approve-web-node-modules:/app/node_modules \
  -v audio-approve-web-next:/app/.next \
  -w /app node:lts-alpine sh -c 'npm install && npm run dev'
```

Страница: <http://localhost:3000>.
Остановить: `docker rm -f audio-approve-web`. Логи: `docker logs -f audio-approve-web`.

Новая зависимость ставится в тот же том: `docker exec audio-approve-web npm install <пакет>`.

## Проверка

Продакшн-сборка, типы и линтер — в одноразовом контейнере, чтобы не мешать dev-серверу:

```sh
docker run --rm -v "$PWD:/src:ro" -v audio-approve-web-node-modules:/build/node_modules \
  node:lts-alpine sh -c 'cd /src && for f in $(ls -A); do cp -r "$f" /build/; done \
  && cd /build && npx next build && npx tsc --noEmit && npx eslint .'
```

Сборка идёт первой: она генерирует типы (`LayoutProps` и другие), без которых `tsc` падает.

## Раскладка

```
app/                      маршруты; layout.tsx — шрифты и метаданные, globals.css — палитра
features/landing/         фича «лендинг»: секции-компоненты
features/room/            фича «комната»: две деки сравнения, волна, комментарии
shared/components/        общие UI-компоненты
shared/lib/cn.ts          склейка классов (tailwind-merge)
```

Лендинг — только серверные компоненты. Экран комнаты — клиентский: в нём `<audio>` и canvas.

## Макет экрана комнаты

`/design/room` — дизайн-макет плеера и комментариев: комната и комментарии выдуманные,
пики и громкость настоящие, из `t1.mp3`. В API макет не ходит. Четыре «версии» —
один и тот же трек с разным усилением, поэтому смена версии в деке перезагрузки
не вызывает; с настоящими HLS-потоками она будет. Звук — копия трека
из корня репозитория, её игнорирует git:

```sh
cp ../t1.mp3 public/demo/t1.mp3
```

После согласования дизайна маршрут уходит, экран переезжает на настоящий адрес комнаты.
`AGENTS.md` создаёт и обновляет сам `next dev`; в нём отсылка к документации Next.js,
которая лежит в `node_modules/next/dist/docs`.
