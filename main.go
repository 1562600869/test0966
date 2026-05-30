package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	restArgs := os.Args[2:]

	var err error

	switch command {
	case "add-hive":
		args := parseArgs(restArgs)
		positionalArgs := getPositionalArgs(restArgs)
		err = AddHiveCommand(positionalArgs, args)
	case "inspect":
		args := parseArgs(restArgs)
		positionalArgs := getPositionalArgs(restArgs)
		err = InspectCommand(positionalArgs, args)
	case "harvest":
		args := parseArgs(restArgs)
		positionalArgs := getPositionalArgs(restArgs)
		err = HarvestCommand(positionalArgs, args)
	case "annual":
		args := parseArgs(restArgs)
		positionalArgs := getPositionalArgs(restArgs)
		err = AnnualCommand(positionalArgs, args)
	case "remind":
		args := parseArgs(restArgs)
		positionalArgs := getPositionalArgs(restArgs)
		err = RemindCommand(positionalArgs, args)
	default:
		fmt.Printf("未知命令: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Printf("错误: %v\n", err)
		os.Exit(1)
	}
}

func getPositionalArgs(args []string) []string {
	var positional []string
	for i := 0; i < len(args); i++ {
		if len(args[i]) > 2 && args[i][:2] == "--" {
			if i+1 < len(args) && (len(args[i+1]) <= 2 || args[i+1][:2] != "--") {
				i++
			}
			continue
		}
		positional = append(positional, args[i])
	}
	return positional
}

func printUsage() {
	fmt.Println("蜂蜜养殖记录工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go add-hive '蜂箱名称' --type 类型 --install-date 日期")
	fmt.Println("  go run main.go inspect 蜂箱ID --date 日期 --queen-status 状态 --population 群势 --disease 病害")
	fmt.Println("  go run main.go harvest 蜂箱ID --date 日期 --honey-kg 蜂蜜重量 --wax-kg 蜂蜡重量")
	fmt.Println("  go run main.go annual")
	fmt.Println("  go run main.go remind")
	fmt.Println()
	fmt.Println("参数说明:")
	fmt.Println("  --type: 意蜂/中蜂/欧黑蜂")
	fmt.Println("  --queen-status: 活跃/未见/疑似更替")
	fmt.Println("  --population: 旺盛/正常/偏弱")
	fmt.Println("  --disease: 无/白垩病/美洲腐臭病/其他")
	fmt.Println("  --install-date, --date: YYYY-MM-DD 格式")
}
