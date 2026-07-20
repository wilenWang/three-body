package save

// migrate 未来版本迁移函数入口
// v1 起始,无实际迁移逻辑
func migrate(s *Snapshot) error {
	// 未来若从 v1 → v2, 在此处填充
	s.Version = CurrentVersion
	return nil
}
