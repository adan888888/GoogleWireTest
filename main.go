package main

import (
	"fmt"
)

//TIP To run your code, right-click the code and select <b>Run</b>. Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.

func main() {
	// 使用 Wire 自动生成的依赖注入代码
	apiService, err := InitializeApiService()
	if err != nil {
		fmt.Printf("初始化服务失败: %v\n", err)
		return
	}

	list, err := apiService.GetStuList()
	if err != nil {
		fmt.Printf("获取学生列表失败: %v\n", err)
		return
	}
	fmt.Println(list)
}

//TIP See GoLand help at <a href="https://www.jetbrains.com/help/go/">jetbrains.com/help/go/</a>.
// Also, you can try interactive lessons for GoLand by selecting 'Help | Learn IDE Features' from the main menu.
