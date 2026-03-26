package handler

import "pet-diary/internal/model"

type HomeViewData struct {
	Title   string
	Pets    []model.Pet
	Diaries []model.Diary
	Error   string
}

type PetViewData struct {
	Title  string
	Pet    *model.Pet
	Diaries []model.Diary
	Error  string
}

type DiaryDetailViewData struct {
	Title string
	Diary *model.Diary
	Pets  []model.Pet
	Error string
}

type DiaryFormViewData struct {
	Title string
	Pet   *model.Pet
	Error string
}
