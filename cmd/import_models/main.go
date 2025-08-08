package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
	"word_go_plus_server/internal/db"
	"word_go_plus_server/internal/models"
)

// 模型分类映射
var categoryMap = map[string]string{
	"house":     "建筑",
	"ship":      "交通工具",
	"tree":      "植物",
	"rock":      "自然",
	"fish":      "动物",
	"bird":      "动物",
	"shark":     "动物",
	"skeleton":  "人物",
	"pirate":    "人物",
	"anne":      "人物",
	"henry":     "人物",
	"mako":      "人物",
	"axe":       "工具",
	"sword":     "武器",
	"pistol":    "武器",
	"rifle":     "武器",
	"cannon":    "武器",
	"cutlass":   "武器",
	"dagger":    "武器",
	"shotgun":   "武器",
	"chest":     "物品",
	"barrel":    "物品",
	"bucket":    "物品",
	"coins":     "物品",
	"gem":       "物品",
	"gold":      "物品",
	"bone":      "物品",
	"lute":      "物品",
	"paper":     "物品",
	"bottle":    "物品",
	"wood":      "物品",
	"wheat":     "物品",
	"anchor":    "物品",
	"dock":      "建筑",
	"sawmill":   "建筑",
	"tentacle":  "生物",
	"bomb":      "物品",
	"chicken":   "食物",
	"skull":     "物品",
	"post":      "建筑",
}

// 获取模型分类
func getCategory(filename string) string {
	filename = strings.ToLower(filename)
	
	for key, category := range categoryMap {
		if strings.Contains(filename, key) {
			return category
		}
	}
	
	// 默认分类
	return "其他"
}

// 生成主题
func generateTheme(filename string) string {
	category := getCategory(filename)
	
	themes := map[string][]string{
		"建筑": {"现代建筑", "古典建筑", "住宅", "商业建筑", "工业建筑"},
		"交通工具": {"汽车", "船舶", "飞机", "摩托车", "自行车"},
		"植物": {"树木", "花卉", "灌木", "草地", "森林"},
		"自然": {"岩石", "山脉", "河流", "海洋", "天空"},
		"动物": {"哺乳动物", "鸟类", "鱼类", "爬行动物", "昆虫"},
		"人物": {"男性", "女性", "儿童", "老人", "角色"},
		"工具": {"手工工具", "电动工具", "园艺工具", "厨房工具", "维修工具"},
		"武器": {"冷兵器", "热兵器", "弓箭", "盾牌", "装甲"},
		"物品": {"家具", "装饰品", "容器", "珠宝", "艺术品"},
		"生物": {"海洋生物", "陆地生物", "飞行生物", "神话生物", "科幻生物"},
		"食物": {"水果", "蔬菜", "肉类", "海鲜", "甜点"},
	}
	
	if themes, exists := themes[category]; exists && len(themes) > 0 {
		// 基于文件名生成一个确定性的索引
		index := 0
		for _, char := range filename {
			index += int(char)
		}
		return themes[index%len(themes)]
	}
	
	return category
}

func main() {
	// 初始化数据库
	db.InitDBProduction()
	
	// 获取现有的用户
	var users []models.User
	if err := db.DB.Find(&users).Error; err != nil {
		log.Fatal("获取用户失败:", err)
	}
	
	if len(users) == 0 {
		log.Fatal("没有找到用户，请先创建用户")
	}
	
	// 获取 models 目录路径
	modelsDir := "static/models"
	if _, err := os.Stat(modelsDir); os.IsNotExist(err) {
		log.Fatal("models 目录不存在:", modelsDir)
	}
	
	// 遍历 models 目录
	files, err := os.ReadDir(modelsDir)
	if err != nil {
		log.Fatal("读取 models 目录失败:", err)
	}
	
	var importedCount int
	var skippedCount int
	
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(strings.ToLower(file.Name()), ".glb") {
			continue
		}
		
		filename := file.Name()
		modelURL := "/static/models/" + filename
		
		// 检查模型是否已存在
		var existingModel models.Model
		if err := db.DB.Where("model_url = ?", modelURL).First(&existingModel).Error; err == nil {
			fmt.Printf("跳过已存在的模型: %s\n", filename)
			skippedCount++
			continue
		}
		
		// 选择用户（轮询方式）
		userIndex := importedCount % len(users)
		user := users[userIndex]
		
		// 生成模型信息
		category := getCategory(filename)
		theme := generateTheme(filename)
		
		// 创建模型记录
		model := models.Model{
			ProjectID:     1, // 默认项目ID
			UserID:        user.ID,
			Theme:         theme,
			SourceType:    "file",
			SourceContent: fmt.Sprintf("从文件导入: %s", filename),
			ModelFormat:   "glb",
			ModelURL:      modelURL,
			PreviewURL:    "", // 暂时为空，后续可以生成预览图
			Quality:       "high",
			Status:        "已完成",
			CreatedAt:     time.Now().Add(time.Duration(-importedCount) * time.Minute),
		}
		
		// 保存到数据库
		if err := db.DB.Create(&model).Error; err != nil {
			log.Printf("保存模型失败 %s: %v\n", filename, err)
			continue
		}
		
		fmt.Printf("成功导入模型: %s (用户: %s, 分类: %s, 主题: %s)\n", 
			filename, user.Username, category, theme)
		importedCount++
	}
	
	fmt.Printf("\n导入完成！\n")
	fmt.Printf("成功导入: %d 个模型\n", importedCount)
	fmt.Printf("跳过已存在: %d 个模型\n", skippedCount)
	fmt.Printf("总计处理: %d 个文件\n", len(files))
} 