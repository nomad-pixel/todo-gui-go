package services

import "github.com/nomad-pixel/gui-go/src/models"

type CategoryService struct {
	categories []models.Category
}

func NewCategoryService() *CategoryService {
	cs := &CategoryService{
		categories: []models.Category{},
	}
	cs.initDefaultCategories()
	return cs
}

func (cs *CategoryService) initDefaultCategories() {
	cs.categories = []models.Category{
		{Name: "Все задачи", Color: "#4A90E2", Icon: "📋"},
		{Name: "Работа", Color: "#7ED321", Icon: "💼"},
		{Name: "Личное", Color: "#F5A623", Icon: "🏠"},
		{Name: "Покупки", Color: "#D0021B", Icon: "🛒"},
		{Name: "Здоровье", Color: "#9013FE", Icon: "💊"},
		{Name: "Обучение", Color: "#50E3C2", Icon: "📚"},
	}
}

func (cs *CategoryService) GetAllCategories() []models.Category {
	return cs.categories
}

func (cs *CategoryService) GetCategoryNames() []string {
	var names []string
	for _, cat := range cs.categories {
		names = append(names, cat.Name)
	}
	return names
}

func (cs *CategoryService) AddCategory(name, icon, color string) {
	category := models.Category{
		Name:  name,
		Icon:  icon,
		Color: color,
	}
	cs.categories = append(cs.categories, category)
}
