package sequence

import "testing"

func TestMysql_Next(t *testing.T) {
	// 准备一个测试数据库（需要提前建好 sequence 表）
	dsn := "root:123456@tcp(127.0.0.1:3306)/gozero?parseTime=true"
	m := NewMysql(dsn)

	// 调用 Next()
	id, err := m.Next()
	if err != nil {
		t.Fatalf("Next() failed: %v", err)
	}

	if id == 0 {
		t.Errorf("expected id > 0, got %d", id)
	}

	t.Logf("Got new id: %d", id)
}
