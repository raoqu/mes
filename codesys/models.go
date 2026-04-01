package codesys

import "time"

type CodeRule struct {
	ID           int64  `gorm:"primaryKey"`
	BizType      string `gorm:"size:64;uniqueIndex;not null"`
	BizName      string `gorm:"size:128;not null"`
	Template     string `gorm:"size:255;not null"`
	SeqName      string `gorm:"size:64;not null"`
	ResetCycle   string `gorm:"size:16;not null;default:none"` // none/day/month/year
	EnableStatus int8   `gorm:"not null;default:1"`
	Remark       string `gorm:"size:255"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (CodeRule) TableName() string {
	return "code_rule"
}

type CodeSequence struct {
	ID         int64  `gorm:"primaryKey"`
	SeqName    string `gorm:"size:64;uniqueIndex;not null"`
	Step       int    `gorm:"not null;default:100"` // 每次预取多少个
	MinValue   int64  `gorm:"not null;default:1"`
	MaxValue   int64  `gorm:"not null;default:9223372036854775807"`
	ResetCycle string `gorm:"size:16;not null;default:none"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (CodeSequence) TableName() string {
	return "code_sequence"
}

type CodeSequenceState struct {
	ID           int64  `gorm:"primaryKey"`
	SeqName      string `gorm:"size:64;not null;uniqueIndex:uk_seq_period"`
	PeriodKey    string `gorm:"size:32;not null;uniqueIndex:uk_seq_period"`
	CurrentValue int64  `gorm:"not null;default:0"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (CodeSequenceState) TableName() string {
	return "code_sequence_state"
}
