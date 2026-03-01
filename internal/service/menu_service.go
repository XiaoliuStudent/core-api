package service

import (
	"core-api/internal/model"
	"core-api/internal/repo"
	"core-api/internal/schema"
	"sort"
	"strconv"
)

type MenuService struct {
	repo *repo.MenuRepo
}

func NewMenuService(repo *repo.MenuRepo) *MenuService {
	return &MenuService{repo: repo}
}

func (s *MenuService) Save(req *schema.MenuReq) error {
	menu := model.Menu{
		ID:     req.ID,
		Name:   req.Name,
		Father: req.Father,
		Level:  req.Level,
		Icon:   req.Icon,
		Path:   req.Path,
		Status: req.Status,
		Type:   req.Type,
		Index:  req.Index,
	}
	err := s.repo.Save(&menu)
	if err != nil {
		return err
	}
	return nil
}

func (s *MenuService) List() ([]*model.Menu, error) {
	menus, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	return s.SerializeMenu(menus)
}

func (s *MenuService) Access(userID int) ([]*model.Menu, error) {
	menus, err := s.repo.Access(userID)
	if err != nil {
		return nil, err
	}

	return s.SerializeMenu(menus)
}

func (s *MenuService) Delete(req *schema.MenuReq) error {
	return s.repo.Delete(req.ID)
}

func (s *MenuService) Sort(req *[]schema.MenuReq) error {
	for _, i := range *req {
		menu := model.Menu{
			Father: i.Father,
			Index:  i.Index,
			Level:  i.Level,
		}
		err := s.repo.Sort(i.ID, &menu)
		if err != nil {
			return err
		}
		if len(i.Menus) > 0 {
			err := s.Sort(&i.Menus)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// SerializeMenu 获取用户的有效菜单
func (s *MenuService) SerializeMenu(menuList []*model.Menu) ([]*model.Menu, error) {
	// 如果为空直接返回
	if len(menuList) == 0 {
		return menuList, nil
	}

	// id map，加速
	var idMap = make(map[int]*model.Menu)
	for i := range menuList {
		idMap[menuList[i].ID] = menuList[i]
	}

	// 按照菜单等级进行循环，将子菜单放到父菜单中，然后再将子菜单进行移除，所有需要倒叙删除
	for _, menu := range menuList {
		if menu.Path == "" {
			menu.Path = strconv.Itoa(menu.ID)
		}
		if parent, ok := idMap[menu.Father]; ok {
			parent.Menus = append(parent.Menus, menu)
			delete(idMap, menu.ID)
		}
	}

	// map 转 slice
	var result []*model.Menu
	for _, menu := range idMap {
		result = append(result, menu)
	}

	// 排序
	sortMenus(result)

	return result, nil
}

func sortMenus(menus []*model.Menu) {
	sort.SliceStable(menus, func(i, j int) bool {
		return menus[i].Index < menus[j].Index
	})
	for _, i := range menus {
		if len(i.Menus) > 0 {
			sortMenus(i.Menus)
		}
	}
}
