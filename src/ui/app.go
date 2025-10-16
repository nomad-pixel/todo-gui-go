package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/nomad-pixel/gui-go/src/services"
)

type TodoApp struct {
	app             fyne.App
	window          fyne.Window
	taskService     *services.TaskService
	categoryService *services.CategoryService
	taskList        *widget.List
	categoryList    *widget.List
	currentCategory string
}

func NewTodoApp() *TodoApp {
	app := app.NewWithID("com.todo.app")
	window := app.NewWindow("📋 Красивый To-Do List")
	window.Resize(fyne.NewSize(800, 600))
	window.CenterOnScreen()

	return &TodoApp{
		app:             app,
		window:          window,
		taskService:     services.NewTaskService(),
		categoryService: services.NewCategoryService(),
		currentCategory: "Все задачи",
	}
}

func (t *TodoApp) createUI() {
	title := widget.NewLabelWithStyle("📋 Мой To-Do List", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	title.TextStyle.Bold = true

	t.categoryList = widget.NewList(
		func() int { return len(t.categoryService.GetAllCategories()) },
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel(""),
				widget.NewLabel(""),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			cont := obj.(*fyne.Container)
			iconLabel := cont.Objects[0].(*widget.Label)
			nameLabel := cont.Objects[1].(*widget.Label)

			categories := t.categoryService.GetAllCategories()
			if id < len(categories) {
				category := categories[id]
				iconLabel.SetText(category.Icon)
				nameLabel.SetText(category.Name)
			}
		},
	)

	t.categoryList.OnSelected = func(id widget.ListItemID) {
		categories := t.categoryService.GetAllCategories()
		if id < len(categories) {
			t.currentCategory = categories[id].Name
			t.refreshTaskList()
		}
	}

	t.taskList = widget.NewList(
		func() int { return len(t.taskService.GetTasksByCategory(t.currentCategory)) },
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewCheck("", nil),
				widget.NewLabel(""),
				widget.NewLabel(""),
				widget.NewButtonWithIcon("", theme.DeleteIcon(), nil),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			cont := obj.(*fyne.Container)
			check := cont.Objects[0].(*widget.Check)
			titleLabel := cont.Objects[1].(*widget.Label)
			dateLabel := cont.Objects[2].(*widget.Label)
			deleteBtn := cont.Objects[3].(*widget.Button)

			tasks := t.taskService.GetTasksByCategory(t.currentCategory)
			if id < len(tasks) {
				task := tasks[id]
				check.SetChecked(task.Completed)
				titleLabel.SetText(task.Title)

				if !task.DueDate.IsZero() {
					dateLabel.SetText(task.DueDate.Format("02.01.2006"))
				} else {
					dateLabel.SetText("")
				}

				check.OnChanged = func(checked bool) {
					task.Completed = checked
					t.taskService.UpdateTask(task)
				}

				deleteBtn.OnTapped = func() {
					t.taskService.DeleteTask(task.ID)
					t.refreshTaskList()
				}
			}
		},
	)

	addTaskBtn := widget.NewButtonWithIcon("Добавить задачу", theme.ContentAddIcon(), t.showAddTaskDialog)
	addCategoryBtn := widget.NewButtonWithIcon("Добавить категорию", theme.FolderNewIcon(), t.showAddCategoryDialog)

	controlPanel := container.NewHBox(
		addTaskBtn,
		addCategoryBtn,
		layout.NewSpacer(),
		widget.NewButtonWithIcon("Очистить выполненные", theme.DeleteIcon(), t.clearCompleted),
	)

	categoryPanel := container.NewBorder(
		widget.NewLabelWithStyle("📁 Категории", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		nil, nil, nil,
		t.categoryList,
	)

	taskPanel := container.NewBorder(
		widget.NewLabelWithStyle("📝 Задачи", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		nil, nil, nil,
		t.taskList,
	)

	content := container.NewHSplit(
		container.NewBorder(nil, nil, nil, nil, categoryPanel),
		container.NewBorder(nil, nil, nil, nil, taskPanel),
	)
	content.SetOffset(0.3)

	mainContainer := container.NewBorder(
		title,
		controlPanel,
		nil, nil,
		content,
	)

	t.window.SetContent(mainContainer)
}

func (t *TodoApp) refreshTaskList() {
	t.taskList.Refresh()
}

func (t *TodoApp) showAddTaskDialog() {
	titleEntry := widget.NewEntry()
	titleEntry.SetPlaceHolder("Название задачи...")

	descEntry := widget.NewMultiLineEntry()
	descEntry.SetPlaceHolder("Описание задачи...")

	categorySelect := widget.NewSelect(t.categoryService.GetCategoryNames(), nil)
	categorySelect.SetSelected(t.currentCategory)

	prioritySelect := widget.NewSelect([]string{"Низкий", "Средний", "Высокий"}, nil)
	prioritySelect.SetSelected("Средний")

	dueDateEntry := widget.NewEntry()
	dueDateEntry.SetPlaceHolder("ДД.ММ.ГГГГ (необязательно)")

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Название:", Widget: titleEntry},
			{Text: "Описание:", Widget: descEntry},
			{Text: "Категория:", Widget: categorySelect},
			{Text: "Приоритет:", Widget: prioritySelect},
			{Text: "Срок:", Widget: dueDateEntry},
		},
	}

	dialog.ShowCustomConfirm("Добавить задачу", "Добавить", "Отмена", form, func(ok bool) {
		if ok && titleEntry.Text != "" {
			var dueDate time.Time
			if dueDateEntry.Text != "" {
				if parsedDate, err := time.Parse("02.01.2006", dueDateEntry.Text); err == nil {
					dueDate = parsedDate
				}
			}

			t.taskService.AddTask(
				titleEntry.Text,
				descEntry.Text,
				categorySelect.Selected,
				prioritySelect.Selected,
				dueDate,
			)
			t.refreshTaskList()
		}
	}, t.window)
}

func (t *TodoApp) showAddCategoryDialog() {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Название категории...")

	iconEntry := widget.NewEntry()
	iconEntry.SetPlaceHolder("Иконка (эмодзи)...")

	colorSelect := widget.NewSelect([]string{"🔵", "🟢", "🟡", "🔴", "🟣", "🟠"}, nil)
	colorSelect.SetSelected("🔵")

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Название:", Widget: nameEntry},
			{Text: "Иконка:", Widget: iconEntry},
			{Text: "Цвет:", Widget: colorSelect},
		},
	}

	dialog.ShowCustomConfirm("Добавить категорию", "Добавить", "Отмена", form, func(ok bool) {
		if ok && nameEntry.Text != "" {
			icon := iconEntry.Text
			if icon == "" {
				icon = "📁"
			}

			t.categoryService.AddCategory(nameEntry.Text, icon, colorSelect.Selected)
			t.categoryList.Refresh()
		}
	}, t.window)
}

func (t *TodoApp) clearCompleted() {
	dialog.ShowConfirm("Подтверждение", "Удалить все выполненные задачи?", func(ok bool) {
		if ok {
			t.taskService.ClearCompleted()
			t.refreshTaskList()
		}
	}, t.window)
}

func (t *TodoApp) Run() {
	t.createUI()
	t.window.ShowAndRun()
}
