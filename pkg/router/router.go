// Package router — группа маршрутов поверх http.ServeMux (в самом ServeMux
// групп нет): у группы общий префикс, а маршруты регистрируются внутри без
// префикса и сразу с правом доступа.
package router

import (
	"net/http"

	"github.com/mxbillx/audio-approve/pkg/middleware"
)

// Group — маршруты с общим префиксом (например "/api/v1").
type Group struct {
	mux    *http.ServeMux
	prefix string
	auth   *middleware.Auth
}

// New подключает к mux группу по префиксу и возвращает её. Путь под
// префиксом, не занятый маршрутами группы, без валидного токена отвечает 401,
// а не 404: гости не отличают чужой маршрут от отсутствующего.
func New(mux *http.ServeMux, prefix string, auth *middleware.Auth) *Group {
	mux.HandleFunc(prefix+"/", func(w http.ResponseWriter, r *http.Request) {
		if auth.Parse(r) == nil {
			middleware.Unauthorized(w)
			return
		}
		http.NotFound(w, r)
	})
	return &Group{mux: mux, prefix: prefix, auth: auth}
}

// HandleFunc регистрирует маршрут, защищённый access-токеном: без валидного
// токена — 401, с ним claims пользователя в контексте запроса
// (middleware.UserFrom). Так регистрируется маршрут по умолчанию: новый
// эндпоинт закрыт, пока его явно не сделают публичным (Public, Optional).
func (g *Group) HandleFunc(method, path string, h http.HandlerFunc) {
	g.register(method, path, g.auth.Required, h)
}

// Public регистрирует маршрут без токена.
func (g *Group) Public(method, path string, h http.HandlerFunc) {
	g.mux.HandleFunc(method+" "+g.prefix+path, h)
}

// Optional регистрирует маршрут «Public / Auth»: токен не обязателен. С
// валидным токеном claims в контексте, иначе запрос проходит анонимно.
func (g *Group) Optional(method, path string, h http.HandlerFunc) {
	g.register(method, path, g.auth.Optional, h)
}

// AdminOnly регистрирует маршрут для роли admin.
func (g *Group) AdminOnly(method, path string, h http.HandlerFunc) {
	g.register(method, path, g.auth.AdminOnly, h)
}

func (g *Group) register(method, path string, wrap func(http.Handler) http.Handler, h http.HandlerFunc) {
	g.mux.Handle(method+" "+g.prefix+path, wrap(h))
}
