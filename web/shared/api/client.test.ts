// Проверка queue-interceptor без бэкенда: мокаем fetch и считаем запросы.
// Запуск: task web_test (см. Taskfile) — компилирует этот файл с клиентом tsc-ом во временную
// папку и запускает node-ом. Новых зависимостей нет.

import assert from "node:assert/strict";
import { HttpClient } from "./client";
import { ApiError } from "./api-error";

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

type Scenario = {
  // access-токен, который считает «новым» защищённый путь.
  validToken: string;
  refreshOk: boolean;
};

// install — ставит fetch-мок и возвращает счётчик запросов по пути.
function install(sc: Scenario) {
  const calls: Record<string, number> = {};
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    calls[url] = (calls[url] ?? 0) + 1;
    const auth = (init?.headers as Record<string, string> | undefined)?.Authorization ?? "";

    if (url.endsWith("/auth/refresh")) {
      await sleep(30); // чтобы 401-запросы успели выстроиться в очередь
      if (!sc.refreshOk) return new Response('{"error":"unauthorized"}', { status: 401 });
      return new Response('{"access_token":"new"}', { status: 200 });
    }
    if (auth === `Bearer ${sc.validToken}`) return new Response('{"ok":true}', { status: 200 });
    return new Response('{"error":"unauthorized"}', { status: 401 });
  }) as typeof fetch;
  return calls;
}

// makeClient — клиент с стором на замыкании; возвращает счётчики сторa.
function makeClient() {
  let token: string | null = "old";
  const counters = { sessionEnded: 0 };
  const client = new HttpClient("/api");
  client.configure({
    getAccessToken: () => token,
    refresh: async () => {
      const r = await fetch("/api/auth/refresh", { method: "POST" });
      if (!r.ok) throw new ApiError(r.status, "unauthorized");
      token = ((await r.json()) as { access_token: string }).access_token;
      return token;
    },
    onSessionEnd: () => {
      token = null;
      counters.sessionEnded++;
    },
  });
  return { client, counters, token: () => token };
}

async function main() {
  // --- 1. Три одновременных 401 → refresh строго один, все три повторены ---
  {
    const calls = install({ validToken: "new", refreshOk: true });
    const { client } = makeClient();
    const results = await Promise.all([client.request("/rooms/1"), client.request("/rooms/2"), client.request("/rooms/3")]);
    assert.deepEqual(results, [{ ok: true }, { ok: true }, { ok: true }]);
    assert.equal(calls["/api/auth/refresh"], 1, "refresh должен уйти ровно один");
    assert.equal(calls["/api/rooms/1"], 2, "каждый запрос повторён один раз");
    assert.equal(calls["/api/rooms/2"], 2);
    assert.equal(calls["/api/rooms/3"], 2);
    console.log("1. один refresh на три одновременных 401: ok");
  }

  // --- 2. Refresh упал → onSessionEnd один раз, все запросы завершились 401 ---
  {
    const calls = install({ validToken: "never", refreshOk: false });
    const { client, counters, token } = makeClient();
    const settled = await Promise.allSettled([client.request("/rooms/1"), client.request("/rooms/2")]);
    assert.equal(settled.filter((s) => s.status === "rejected").length, 2, "оба запроса должны упасть");
    assert.equal(calls["/api/auth/refresh"], 1, "refresh уходит один");
    assert.equal(counters.sessionEnded, 1, "onSessionEnd — строго один раз на все упавшие запросы");
    assert.equal(token(), null, "токен очищен");
    console.log("2. неудачный refresh разлогинивает: ok");
  }

  // --- 3. После неудачи следующий 401 запускает НОВЫЙ refresh (refreshing сброшен) ---
  {
    // Один общий счётчик refresh на оба этапа — он должен показать 2 вызова.
    let refreshCalls = 0;
    let token: string | null = "old";
    const installWith = (refreshOk: boolean, validToken: string) => {
      globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        if (url.endsWith("/auth/refresh")) {
          refreshCalls++;
          await sleep(20);
          if (!refreshOk) return new Response('{"error":"unauthorized"}', { status: 401 });
          token = validToken;
          return new Response(`{"access_token":"${validToken}"}`, { status: 200 });
        }
        const auth = (init?.headers as Record<string, string> | undefined)?.Authorization ?? "";
        return auth === `Bearer ${validToken}`
          ? new Response('{"ok":true}', { status: 200 })
          : new Response('{"error":"unauthorized"}', { status: 401 });
      }) as typeof fetch;
    };
    const client = new HttpClient("/api");
    client.configure({
      getAccessToken: () => token,
      refresh: async () => {
        const r = await fetch("/api/auth/refresh", { method: "POST" });
        if (!r.ok) throw new ApiError(r.status, "unauthorized");
        return ((await r.json()) as { access_token: string }).access_token;
      },
      onSessionEnd: () => {
        token = null;
      },
    });

    // Этап 1: refresh падает → запрос отклонён, refreshing должен сброситься.
    installWith(false, "never");
    await assert.rejects(client.request("/rooms/first"), ApiError);
    assert.equal(refreshCalls, 1);

    // Этап 2: refresh починили → новый 401 запускает ВТОРОЙ refresh и проходит.
    installWith(true, "new");
    assert.deepEqual(await client.request("/rooms/second"), { ok: true });
    assert.equal(refreshCalls, 2, "после неудачи refreshing сброшен — ушёл новый refresh");
    console.log("3. refreshing сбрасывается после неудачи, следующий refresh работает: ok");
  }

  // --- 4. skipAuthRefresh: 401 с refresh-ручки не запускает второй refresh ---
  {
    const calls = install({ validToken: "never", refreshOk: false });
    const { client } = makeClient();
    await assert.rejects(client.request("/auth/refresh", { method: "POST", auth: false, skipAuthRefresh: true }), ApiError);
    assert.equal(calls["/api/auth/refresh"], 1, "ровно один запрос — без повторов");
    console.log("4. skipAuthRefresh не зацикливается: ok");
  }

  // --- 5. Повторный 401 после успешного refresh — не бесконечный цикл ---
  {
    // refresh «успешен», но токен всё равно не принимают.
    const calls = install({ validToken: "impossible", refreshOk: true });
    const { client } = makeClient();
    await assert.rejects(client.request("/rooms/1"), (e: unknown) => e instanceof ApiError && e.status === 401);
    assert.equal(calls["/api/auth/refresh"], 1, "после повтора с новым токеном второй 401 не ретраится");
    console.log("5. нет бесконечного цикла: ok");
  }

  console.log("\nВсе проверки queue-interceptor пройдены.");
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
