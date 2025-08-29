package router

import (
	"fmt"
	"sync"

	"github.com/gin-gonic/gin"
)

// RouteRegistry 路由注册器
type RouteRegistry struct {
	routes map[string]*RouteInfo
	mu     sync.RWMutex
}

// RouteInfo 路由信息
type RouteInfo struct {
	Name        string            `json:"name"`        // 路由名称
	Path        string            `json:"path"`        // 路由路径
	Method      string            `json:"method"`      // HTTP方法
	Handler     gin.HandlerFunc   `json:"-"`           // 处理函数
	Middleware  []gin.HandlerFunc `json:"-"`           // 中间件
	Description string            `json:"description"` // 路由描述
	Group       string            `json:"group"`       // 路由组
	Tags        []string          `json:"tags"`        // 标签
}

// NewRouteRegistry 创建新的路由注册器
func NewRouteRegistry() *RouteRegistry {
	return &RouteRegistry{
		routes: make(map[string]*RouteInfo),
	}
}

// RegisterRoute 注册路由
func (rr *RouteRegistry) RegisterRoute(info *RouteInfo) error {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	if info.Name == "" {
		return fmt.Errorf("路由名称不能为空")
	}

	if info.Path == "" {
		return fmt.Errorf("路由路径不能为空")
	}

	if info.Handler == nil {
		return fmt.Errorf("路由处理函数不能为空")
	}

	// 生成路由键
	routeKey := fmt.Sprintf("%s:%s", info.Method, info.Path)
	
	// 检查路由是否已存在
	if _, exists := rr.routes[routeKey]; exists {
		return fmt.Errorf("路由已存在: %s", routeKey)
	}

	rr.routes[routeKey] = info
	return nil
}

// UnregisterRoute 注销路由
func (rr *RouteRegistry) UnregisterRoute(method, path string) error {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	routeKey := fmt.Sprintf("%s:%s", method, path)
	
	if _, exists := rr.routes[routeKey]; !exists {
		return fmt.Errorf("路由不存在: %s", routeKey)
	}

	delete(rr.routes, routeKey)
	return nil
}

// GetRoute 获取路由信息
func (rr *RouteRegistry) GetRoute(method, path string) (*RouteInfo, error) {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	routeKey := fmt.Sprintf("%s:%s", method, path)
	
	route, exists := rr.routes[routeKey]
	if !exists {
		return nil, fmt.Errorf("路由不存在: %s", routeKey)
	}

	return route, nil
}

// GetAllRoutes 获取所有路由
func (rr *RouteRegistry) GetAllRoutes() map[string]*RouteInfo {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	// 创建副本
	routes := make(map[string]*RouteInfo)
	for key, route := range rr.routes {
		routes[key] = route
	}

	return routes
}

// GetRoutesByGroup 根据组获取路由
func (rr *RouteRegistry) GetRoutesByGroup(group string) []*RouteInfo {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	var routes []*RouteInfo
	for _, route := range rr.routes {
		if route.Group == group {
			routes = append(routes, route)
		}
	}

	return routes
}

// GetRoutesByTag 根据标签获取路由
func (rr *RouteRegistry) GetRoutesByTag(tag string) []*RouteInfo {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	var routes []*RouteInfo
	for _, route := range rr.routes {
		for _, routeTag := range route.Tags {
			if routeTag == tag {
				routes = append(routes, route)
				break
			}
		}
	}

	return routes
}

// ApplyRoutes 应用路由到Gin引擎
func (rr *RouteRegistry) ApplyRoutes(engine *gin.Engine) error {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	for _, route := range rr.routes {
		// 根据HTTP方法注册路由
		switch route.Method {
		case "GET":
			engine.GET(route.Path, append(route.Middleware, route.Handler)...)
		case "POST":
			engine.POST(route.Path, append(route.Middleware, route.Handler)...)
		case "PUT":
			engine.PUT(route.Path, append(route.Middleware, route.Handler)...)
		case "DELETE":
			engine.DELETE(route.Path, append(route.Middleware, route.Handler)...)
		case "PATCH":
			engine.PATCH(route.Path, append(route.Middleware, route.Handler)...)
		case "HEAD":
			engine.HEAD(route.Path, append(route.Middleware, route.Handler)...)
		case "OPTIONS":
			engine.OPTIONS(route.Path, append(route.Middleware, route.Handler)...)
		default:
			return fmt.Errorf("不支持的HTTP方法: %s", route.Method)
		}
	}

	return nil
}

// ClearRoutes 清空所有路由
func (rr *RouteRegistry) ClearRoutes() {
	rr.mu.Lock()
	defer rr.mu.Unlock()

	rr.routes = make(map[string]*RouteInfo)
}

// GetRouteCount 获取路由数量
func (rr *RouteRegistry) GetRouteCount() int {
	rr.mu.RLock()
	defer rr.mu.RUnlock()

	return len(rr.routes)
}
