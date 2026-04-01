package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"mes/codesys"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	// 改成你的 MySQL 连接
	dsn := "root:123456@tcp(127.0.0.1:3306)/mes_demo?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("open db failed: %v", err)
	}

	svc := codesys.NewCodeService(db)

	if err := svc.AutoMigrate(); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	ctx := context.Background()

	// 初始化 sequence
	err = svc.EnsureSequence(ctx, &codesys.CodeSequence{
		SeqName:    "work_order_seq",
		Step:       100,
		MinValue:   1,
		MaxValue:   99999999,
		ResetCycle: "day",
	})
	if err != nil {
		log.Fatalf("ensure sequence failed: %v", err)
	}

	// 初始化规则
	err = svc.EnsureRule(ctx, &codesys.CodeRule{
		BizType:      "work_order",
		BizName:      "工单编号",
		Template:     "GD{yyMMdd}-{03$machine}_{05seq}",
		SeqName:      "work_order_seq",
		ResetCycle:   "day",
		EnableStatus: 1,
		Remark:       "工单按天递增",
	})
	if err != nil {
		log.Fatalf("ensure rule failed: %v", err)
	}

	// 单个生成
	code, err := svc.Generate(ctx, codesys.GenerateRequest{
		BizType: "work_order",
		Vars: map[string]any{
			"machine": 12,
		},
		Time: time.Date(2026, 3, 31, 10, 30, 0, 0, time.Local),
	})
	if err != nil {
		log.Fatalf("generate failed: %v", err)
	}

	fmt.Println("single:", code)

	// 批量生成
	codes, err := svc.GenerateBatch(ctx, codesys.GenerateRequest{
		BizType: "work_order",
		Vars: map[string]any{
			"machine": 12,
		},
		Time:  time.Date(2026, 3, 31, 10, 30, 0, 0, time.Local),
		Count: 5,
	})
	if err != nil {
		log.Fatalf("generate batch failed: %v", err)
	}

	fmt.Println("batch:")
	for _, c := range codes {
		fmt.Println(c)
	}
}
