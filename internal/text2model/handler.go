package text2model

import (
    "net/http"
    "encoding/json"
    "strings"
    "fmt"
    "word_go_plus_server/internal/db"
    "word_go_plus_server/internal/modelsearch"
    "word_go_plus_server/internal/models"
)

type Text2ModelRequest struct {
    Desc string `json:"desc"`
}

type Text2ModelResponse struct {
    Code     int    `json:"code"`
    Message  string `json:"message,omitempty"`
    ModelURL string `json:"modelURL,omitempty"`
}

type ModelSearchRequest struct {
    Theme    string `json:"theme"`
    Username string `json:"username"`
    UserID   string `json:"userId"`
    Date     string `json:"date"`
}

// 文字转模型（模拟实现）
func Text2ModelHandler(w http.ResponseWriter, r *http.Request) {
    var req Text2ModelRequest
    _ = json.NewDecoder(r.Body).Decode(&req)
    // 这里应调用实际的AI/后端服务生成模型，现模拟返回
    resp := Text2ModelResponse{
        Code:     0,
        Message:  "生成成功",
        ModelURL: "/static/demo/model-sample.glb",
    }
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(resp)
}

// 模型搜索
func ModelSearchHandler(w http.ResponseWriter, r *http.Request) {
    var req ModelSearchRequest
    _ = json.NewDecoder(r.Body).Decode(&req)
    params := modelsearch.SearchParams{
        Theme:    strings.TrimSpace(req.Theme),
        Username: strings.TrimSpace(req.Username),
        Date:     strings.TrimSpace(req.Date),
    }
    if req.UserID != "" {
        // 转换为 uint
        var uid uint
        _, _ = fmt.Sscanf(req.UserID, "%d", &uid)
        params.UserID = uid
    }
    modelsList, err := modelsearch.SearchModels(db.DB, params)
    if err != nil {
        w.WriteHeader(http.StatusInternalServerError)
        _ = json.NewEncoder(w).Encode(map[string]interface{}{"code": 1, "message": "搜索失败"})
        return
    }
    // 查询用户名
    userMap := map[uint]string{}
    for _, m := range modelsList {
        if _, ok := userMap[m.UserID]; !ok {
            var user models.User
            if err := db.DB.First(&user, m.UserID).Error; err == nil {
                userMap[m.UserID] = user.Username
            } else {
                userMap[m.UserID] = "" // 未知
            }
        }
    }
    // 返回模型及用户名
    type ModelWithUser struct {
        models.Model
        Username string `json:"username"`
    }
    var result []ModelWithUser
    for _, m := range modelsList {
        result = append(result, ModelWithUser{Model: m, Username: userMap[m.UserID]})
    }
    _ = json.NewEncoder(w).Encode(map[string]interface{}{"code": 0, "models": result})
} 