package feed

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const defaultItems = 60

// fill 把 seed 重复拼到不少于 n 字节再按字节裁剪，尾部保证是合法 UTF-8。
func fill(seed string, n int) string {
	var b strings.Builder
	for b.Len() < n {
		b.WriteString(seed)
	}
	s := b.String()
	for len(s) > n {
		s = s[:len(s)-1]
	}
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

// SeedItems 生成确定性数据集（无随机、无墙钟）：每条 body 40000 字节，
// 50 条全字段约 2.0MiB —— 这正是移动端首屏必须裁掉的那 2MB。
func SeedItems(n int) []Item {
	if n <= 0 {
		n = defaultItems
	}
	items := make([]Item, 0, n)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("ITEM-%04d", i+1)
		title := fmt.Sprintf("B5 自适应商品标题 %s", id)
		body := fill(id+" 详情正文: 棉质面料 12 个月保修 全国包邮; ", 40000)
		summary := fill(id+" 极简摘要：通勤百搭，含三档响应式配图与标签。", 1000)
		gallery := make([]Gallery, 0, 8)
		for g := 0; g < 8; g++ {
			gallery = append(gallery, Gallery{
				URL:     fmt.Sprintf("https://cdn.example.invalid/img/%s/g%02d.jpg", id, g),
				W:       1200,
				H:       900,
				Caption: fmt.Sprintf("%s 实拍图 %02d", id, g),
			})
		}
		attrs := make(map[string]string, 12)
		for k := 0; k < 12; k++ {
			attrs[fmt.Sprintf("attr_%02d", k)] = fmt.Sprintf("value-%s-%02d", id, k)
		}
		base := "https://cdn.example.invalid/img/" + id
		items = append(items, Item{
			ID:      id,
			Title:   title,
			Body:    body,
			Gallery: gallery,
			Attrs:   attrs,
			Summary: summary,
			Tags:    []string{"家居", "新品", "包邮", "七天无理由", "官方"},
			Image: Image{
				Src:    base + ".jpg?w=480",
				Srcset: base + ".jpg?w=480 480w, " + base + ".jpg?w=960 960w, " + base + ".jpg?w=1440 1440w",
				Sizes:  "(max-width: 480px) 100vw, (max-width: 1024px) 50vw, 720px",
				W:      1440,
				H:      1080,
				Alt:    title,
			},
		})
	}
	return items
}
