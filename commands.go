package main

import (
	"fmt"
	"sort"
	"strconv"
	"time"
)

type Args map[string]string

func parseArgs(args []string) Args {
	result := make(Args)
	for i := 0; i < len(args); i++ {
		if len(args[i]) > 2 && args[i][:2] == "--" {
			key := args[i][2:]
			if i+1 < len(args) && (len(args[i+1]) <= 2 || args[i+1][:2] != "--") {
				result[key] = args[i+1]
				i++
			} else {
				result[key] = "true"
			}
		}
	}
	return result
}

func AddHiveCommand(positionalArgs []string, args Args) error {
	if len(positionalArgs) < 1 {
		return fmt.Errorf("请提供蜂箱名称")
	}

	name := positionalArgs[0]
	hiveType := HiveType(args["type"])
	installDateStr := args["install-date"]

	if hiveType == "" {
		return fmt.Errorf("请提供 --type 参数（意蜂/中蜂/欧黑蜂）")
	}
	if !IsValidHiveType(hiveType) {
		return fmt.Errorf("蜂种无效，必须是：意蜂/中蜂/欧黑蜂")
	}
	if installDateStr == "" {
		return fmt.Errorf("请提供 --install-date 参数（YYYY-MM-DD）")
	}

	installDate, err := time.Parse("2006-01-02", installDateStr)
	if err != nil {
		return fmt.Errorf("日期格式错误，请使用 YYYY-MM-DD 格式")
	}

	store, err := LoadData()
	if err != nil {
		return err
	}

	hive := Hive{
		Name:        name,
		Type:        hiveType,
		InstallDate: installDate,
	}
	hiveID := store.AddHive(hive)

	if err := SaveData(store); err != nil {
		return err
	}

	fmt.Printf("成功添加蜂箱: ID=%d, 名称=%s, 类型=%s, 安装日期=%s\n",
		hiveID, hive.Name, hive.Type, hive.InstallDate.Format("2006-01-02"))
	return nil
}

func InspectCommand(positionalArgs []string, args Args) error {
	if len(positionalArgs) < 1 {
		return fmt.Errorf("请提供蜂箱ID")
	}

	hiveID, err := strconv.Atoi(positionalArgs[0])
	if err != nil {
		return fmt.Errorf("蜂箱ID必须是数字")
	}

	dateStr := args["date"]
	queenStatus := QueenStatus(args["queen-status"])
	population := Population(args["population"])
	disease := Disease(args["disease"])

	if dateStr == "" {
		return fmt.Errorf("请提供 --date 参数（YYYY-MM-DD）")
	}
	if queenStatus == "" {
		return fmt.Errorf("请提供 --queen-status 参数（活跃/未见/疑似更替）")
	}
	if !IsValidQueenStatus(queenStatus) {
		return fmt.Errorf("蜂王状态无效，必须是：活跃/未见/疑似更替")
	}
	if population == "" {
		return fmt.Errorf("请提供 --population 参数（旺盛/正常/偏弱）")
	}
	if !IsValidPopulation(population) {
		return fmt.Errorf("群势无效，必须是：旺盛/正常/偏弱")
	}
	if disease == "" {
		return fmt.Errorf("请提供 --disease 参数（无/白垩病/美洲腐臭病/其他）")
	}
	if !IsValidDisease(disease) {
		return fmt.Errorf("病害无效，必须是：无/白垩病/美洲腐臭病/其他")
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Errorf("日期格式错误，请使用 YYYY-MM-DD 格式")
	}

	store, err := LoadData()
	if err != nil {
		return err
	}

	if store.GetHive(hiveID) == nil {
		return fmt.Errorf("蜂箱ID=%d 不存在", hiveID)
	}

	inspection := Inspection{
		HiveID:      hiveID,
		Date:        date,
		QueenStatus: queenStatus,
		Population:  population,
		Disease:     disease,
	}
	store.AddInspection(inspection)

	if err := SaveData(store); err != nil {
		return err
	}

	fmt.Printf("成功记录检查: 蜂箱ID=%d, 日期=%s, 蜂王状态=%s, 群势=%s, 病害=%s\n",
		inspection.HiveID, inspection.Date.Format("2006-01-02"),
		inspection.QueenStatus, inspection.Population, inspection.Disease)
	return nil
}

func HarvestCommand(positionalArgs []string, args Args) error {
	if len(positionalArgs) < 1 {
		return fmt.Errorf("请提供蜂箱ID")
	}

	hiveID, err := strconv.Atoi(positionalArgs[0])
	if err != nil {
		return fmt.Errorf("蜂箱ID必须是数字")
	}

	dateStr := args["date"]
	honeyKgStr := args["honey-kg"]
	waxKgStr := args["wax-kg"]

	if dateStr == "" {
		return fmt.Errorf("请提供 --date 参数（YYYY-MM-DD）")
	}
	if honeyKgStr == "" {
		return fmt.Errorf("请提供 --honey-kg 参数")
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return fmt.Errorf("日期格式错误，请使用 YYYY-MM-DD 格式")
	}

	honeyKg, err := strconv.ParseFloat(honeyKgStr, 64)
	if err != nil {
		return fmt.Errorf("--honey-kg 必须是数字")
	}
	if honeyKg <= 0 {
		return fmt.Errorf("--honey-kg 必须是正数")
	}

	waxKg := 0.0
	if waxKgStr != "" {
		waxKg, err = strconv.ParseFloat(waxKgStr, 64)
		if err != nil {
			return fmt.Errorf("--wax-kg 必须是数字")
		}
		if waxKg < 0 {
			return fmt.Errorf("--wax-kg 不能是负数")
		}
	}

	store, err := LoadData()
	if err != nil {
		return err
	}

	if store.GetHive(hiveID) == nil {
		return fmt.Errorf("蜂箱ID=%d 不存在", hiveID)
	}

	harvest := Harvest{
		HiveID:  hiveID,
		Date:    date,
		HoneyKg: honeyKg,
		WaxKg:   waxKg,
	}
	store.AddHarvest(harvest)

	if err := SaveData(store); err != nil {
		return err
	}

	fmt.Printf("成功记录采收: 蜂箱ID=%d, 日期=%s, 蜂蜜=%.1fkg, 蜂蜡=%.1fkg\n",
		harvest.HiveID, harvest.Date.Format("2006-01-02"),
		harvest.HoneyKg, harvest.WaxKg)
	return nil
}

func AnnualCommand(positionalArgs []string, args Args) error {
	store, err := LoadData()
	if err != nil {
		return err
	}

	if len(store.Hives) == 0 {
		fmt.Println("暂无蜂箱数据")
		return nil
	}

	fmt.Println("=== 年度汇总 ===")
	fmt.Println()

	for _, hive := range store.Hives {
		totalHoney := 0.0
		totalWax := 0.0
		inspectionCount := 0

		for _, harvest := range store.Harvests {
			if harvest.HiveID == hive.ID {
				totalHoney += harvest.HoneyKg
				totalWax += harvest.WaxKg
			}
		}

		for _, inspection := range store.Inspections {
			if inspection.HiveID == hive.ID {
				inspectionCount++
			}
		}

		fmt.Printf("蜂箱 #%d - %s (%s)\n", hive.ID, hive.Name, hive.Type)
		fmt.Printf("  安装日期: %s\n", hive.InstallDate.Format("2006-01-02"))
		fmt.Printf("  检查次数: %d 次\n", inspectionCount)
		fmt.Printf("  采蜜总量: %.1f kg\n", totalHoney)
		fmt.Printf("  蜂蜡总量: %.1f kg\n", totalWax)
		fmt.Println()
	}

	return nil
}

func RemindCommand(positionalArgs []string, args Args) error {
	store, err := LoadData()
	if err != nil {
		return err
	}

	if len(store.Hives) == 0 {
		fmt.Println("暂无蜂箱数据")
		return nil
	}

	now := time.Now()
	remindDays := 14
	needRemind := make([]Hive, 0)
	hiveLastInspect := make(map[int]time.Time)
	hiveHasInspect := make(map[int]bool)

	for _, inspection := range store.Inspections {
		if last, ok := hiveLastInspect[inspection.HiveID]; !ok || inspection.Date.After(last) {
			hiveLastInspect[inspection.HiveID] = inspection.Date
			hiveHasInspect[inspection.HiveID] = true
		}
	}

	for _, hive := range store.Hives {
		lastInspect, ok := hiveLastInspect[hive.ID]
		if !ok {
			lastInspect = hive.InstallDate
		}
		daysSince := int(now.Sub(lastInspect).Hours() / 24)
		if daysSince > remindDays {
			needRemind = append(needRemind, hive)
		}
	}

	if len(needRemind) == 0 {
		fmt.Println("所有蜂箱检查记录都在14天内，无需提醒")
		return nil
	}

	sort.Slice(needRemind, func(i, j int) bool {
		getDays := func(h Hive) int {
			lastInspect, ok := hiveLastInspect[h.ID]
			if !ok {
				lastInspect = h.InstallDate
			}
			return int(now.Sub(lastInspect).Hours() / 24)
		}
		return getDays(needRemind[i]) > getDays(needRemind[j])
	})

	fmt.Printf("=== 需要检查提醒（超过%d天） ===\n", remindDays)
	fmt.Println()

	for _, hive := range needRemind {
		lastInspect, hasInspect := hiveLastInspect[hive.ID]
		var daysSince int
		var lastDateStr string

		if !hasInspect {
			daysSince = int(now.Sub(hive.InstallDate).Hours() / 24)
			lastDateStr = "（从未检查）"
		} else {
			daysSince = int(now.Sub(lastInspect).Hours() / 24)
			lastDateStr = lastInspect.Format("2006-01-02")
		}

		fmt.Printf("蜂箱 #%d - %s (%s)\n", hive.ID, hive.Name, hive.Type)
		fmt.Printf("  上次检查: %s\n", lastDateStr)
		fmt.Printf("  距今天数: %d 天\n", daysSince)
		fmt.Println()
	}

	return nil
}
