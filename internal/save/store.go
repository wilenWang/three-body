package save

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/wilenWang/three-body/internal/domain"
)

// Save 原子写入存档;传入 slot 空则自动分配
func Save(slot string, s *Snapshot) (string, error) {
	dir, err := SavesDir()
	if err != nil {
		return "", err
	}
	if err := EnsureDir(dir); err != nil {
		return "", err
	}
	if slot == "" {
		slot, err = allocateSlot(dir)
		if err != nil {
			return "", err
		}
	}
	s.UpdatedAt = time.Now()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = s.UpdatedAt
	}
	if s.Version == 0 {
		s.Version = CurrentVersion
	}
	path := filepath.Join(dir, slot+".json")
	return path, atomicWrite(path, s)
}

// Load 读入指定 slot;若 version 高于本程序支持,报错
func Load(slot string) (*Snapshot, error) {
	dir, err := SavesDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, slot+".json")
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var s Snapshot
	if err := json.NewDecoder(f).Decode(&s); err != nil {
		// 保留损坏档
		corrupt := filepath.Join(dir, slot+".corrupt.json")
		_ = os.Rename(path, corrupt)
		return nil, fmt.Errorf("decode failed (saved copy to %s): %w", corrupt, err)
	}
	if s.Version > CurrentVersion {
		return nil, fmt.Errorf("save version %d is newer than supported %d", s.Version, CurrentVersion)
	}
	if s.Version < CurrentVersion {
		if err := migrate(&s); err != nil {
			return nil, err
		}
	}
	return &s, nil
}

// snapshotHead 只解码存档头部字段,供 List 展示用,避免反序列化完整大事记。
// 注意:domain.Player/Turn 无 json tag,JSON 键名与字段名一致(首字母大写),此处需对齐。
type snapshotHead struct {
	Version   int       `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
	Life      struct {
		Player struct {
			Name    string         `json:"Name"`
			Dynasty domain.Dynasty `json:"Dynasty"`
			Alive   bool           `json:"Alive"`
		} `json:"Player"`
		Turn struct {
			Age int `json:"Age"`
		} `json:"Turn"`
	} `json:"life"`
}

// List 列出所有存档 slot,按 UpdatedAt 倒序
func List() ([]ListItem, error) {
	dir, err := SavesDir()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var items []ListItem
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") || strings.Contains(e.Name(), ".corrupt.") || strings.HasSuffix(e.Name(), ".tmp") {
			continue
		}
		slot := strings.TrimSuffix(e.Name(), ".json")
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			items = append(items, ListItem{Slot: slot, Corrupt: true})
			continue
		}
		var head snapshotHead
		if err := json.Unmarshal(data, &head); err != nil {
			// 损坏档:与 Load 行为对齐,改名保留后标记
			_ = os.Rename(path, filepath.Join(dir, slot+".corrupt.json"))
			items = append(items, ListItem{Slot: slot, Corrupt: true})
			continue
		}
		if head.Version > CurrentVersion {
			items = append(items, ListItem{Slot: slot, Corrupt: true})
			continue
		}
		items = append(items, ListItem{
			Slot:      slot,
			UpdatedAt: head.UpdatedAt,
			Name:      head.Life.Player.Name,
			Dynasty:   head.Life.Player.Dynasty.String(),
			Age:       head.Life.Turn.Age,
			Alive:     head.Life.Player.Alive,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

// Delete 删除某个 slot
func Delete(slot string) error {
	dir, err := SavesDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, slot+".json"))
}

// ListItem 列表项
type ListItem struct {
	Slot      string
	Name      string
	Dynasty   string
	Age       int
	Alive     bool
	UpdatedAt time.Time
	Corrupt   bool
}

// allocateSlot save_001, save_002, ...
func allocateSlot(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	max := 0
	for _, e := range entries {
		var n int
		if _, err := fmt.Sscanf(e.Name(), "save_%03d.json", &n); err == nil {
			if n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("save_%03d", max+1), nil
}
