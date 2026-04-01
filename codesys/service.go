package codesys

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type GenerateRequest struct {
	BizType string
	Vars    map[string]any
	Time    time.Time
	Count   int
}

type seqRange struct {
	Current int64
	Max     int64
}

type rangeAllocator struct {
	mu       sync.Mutex
	rangeVal seqRange
}

type CodeService struct {
	db         *gorm.DB
	ruleCache  sync.Map // map[string]*CodeRule
	rangeCache sync.Map // map[string]*rangeAllocator
}

func NewCodeService(db *gorm.DB) *CodeService {
	return &CodeService{db: db}
}

func (s *CodeService) AutoMigrate() error {
	return s.db.AutoMigrate(
		&CodeRule{},
		&CodeSequence{},
		&CodeSequenceState{},
	)
}

func (s *CodeService) ClearRuleCache(bizType string) {
	if bizType == "" {
		s.ruleCache = sync.Map{}
		return
	}
	s.ruleCache.Delete(bizType)
}

func (s *CodeService) getRule(bizType string) (*CodeRule, error) {
	if v, ok := s.ruleCache.Load(bizType); ok {
		return v.(*CodeRule), nil
	}

	var rule CodeRule
	err := s.db.Where("biz_type = ? AND enable_status = 1", bizType).First(&rule).Error
	if err != nil {
		return nil, err
	}

	s.ruleCache.Store(bizType, &rule)
	return &rule, nil
}

func (s *CodeService) EnsureRule(ctx context.Context, rule *CodeRule) error {
	if rule == nil {
		return errors.New("rule is nil")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cnt int64
		if err := tx.Model(&CodeRule{}).Where("biz_type = ?", rule.BizType).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt > 0 {
			if err := tx.Model(&CodeRule{}).
				Where("biz_type = ?", rule.BizType).
				Updates(map[string]any{
					"biz_name":      rule.BizName,
					"template":      rule.Template,
					"seq_name":      rule.SeqName,
					"reset_cycle":   rule.ResetCycle,
					"enable_status": rule.EnableStatus,
					"remark":        rule.Remark,
				}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Create(rule).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *CodeService) EnsureSequence(ctx context.Context, seq *CodeSequence) error {
	if seq == nil {
		return errors.New("sequence is nil")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cnt int64
		if err := tx.Model(&CodeSequence{}).Where("seq_name = ?", seq.SeqName).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt > 0 {
			if err := tx.Model(&CodeSequence{}).
				Where("seq_name = ?", seq.SeqName).
				Updates(map[string]any{
					"step":        seq.Step,
					"min_value":   seq.MinValue,
					"max_value":   seq.MaxValue,
					"reset_cycle": seq.ResetCycle,
				}).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Create(seq).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *CodeService) Generate(ctx context.Context, req GenerateRequest) (string, error) {
	if req.BizType == "" {
		return "", errors.New("bizType is required")
	}
	if req.Time.IsZero() {
		req.Time = time.Now()
	}

	rule, err := s.getRule(req.BizType)
	if err != nil {
		return "", err
	}

	tokens, err := ParseTemplate(rule.Template)
	if err != nil {
		return "", err
	}

	periodKey := buildPeriodKey(rule.ResetCycle, req.Time)

	seq, err := s.nextSeq(ctx, rule.SeqName, periodKey, 0)
	if err != nil {
		return "", err
	}

	return Render(tokens, req.Vars, req.Time, seq)
}

func (s *CodeService) GenerateBatch(ctx context.Context, req GenerateRequest) ([]string, error) {
	if req.BizType == "" {
		return nil, errors.New("bizType is required")
	}
	if req.Count <= 0 {
		req.Count = 1
	}
	if req.Time.IsZero() {
		req.Time = time.Now()
	}

	rule, err := s.getRule(req.BizType)
	if err != nil {
		return nil, err
	}

	tokens, err := ParseTemplate(rule.Template)
	if err != nil {
		return nil, err
	}

	periodKey := buildPeriodKey(rule.ResetCycle, req.Time)

	seqs, err := s.nextSeqBatch(ctx, rule.SeqName, periodKey, req.Count)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(seqs))
	for _, seq := range seqs {
		code, err := Render(tokens, req.Vars, req.Time, seq)
		if err != nil {
			return nil, err
		}
		out = append(out, code)
	}

	return out, nil
}

func (s *CodeService) nextSeq(ctx context.Context, seqName, periodKey string, stepHint int) (int64, error) {
	key := seqName + ":" + periodKey

	val, _ := s.rangeCache.LoadOrStore(key, &rangeAllocator{
		rangeVal: seqRange{Current: 1, Max: 0},
	})
	alloc := val.(*rangeAllocator)

	alloc.mu.Lock()
	defer alloc.mu.Unlock()

	if alloc.rangeVal.Current <= alloc.rangeVal.Max {
		n := alloc.rangeVal.Current
		alloc.rangeVal.Current++
		return n, nil
	}

	start, end, err := s.fetchRangeFromDB(ctx, seqName, periodKey, stepHint)
	if err != nil {
		return 0, err
	}

	alloc.rangeVal.Current = start + 1
	alloc.rangeVal.Max = end
	return start, nil
}

func (s *CodeService) nextSeqBatch(ctx context.Context, seqName, periodKey string, count int) ([]int64, error) {
	key := seqName + ":" + periodKey

	val, _ := s.rangeCache.LoadOrStore(key, &rangeAllocator{
		rangeVal: seqRange{Current: 1, Max: 0},
	})
	alloc := val.(*rangeAllocator)

	alloc.mu.Lock()
	defer alloc.mu.Unlock()

	available := 0
	if alloc.rangeVal.Current <= alloc.rangeVal.Max {
		available = int(alloc.rangeVal.Max - alloc.rangeVal.Current + 1)
	}

	if available < count {
		need := count - available
		stepHint := need
		if stepHint < 100 {
			stepHint = 100
		}
		start, end, err := s.fetchRangeFromDB(ctx, seqName, periodKey, stepHint)
		if err != nil {
			return nil, err
		}

		// 简化实现：直接用新号段覆盖内存段
		// 生产中如需极致利用，可改为多号段队列
		alloc.rangeVal.Current = start
		alloc.rangeVal.Max = end
	}

	if alloc.rangeVal.Current+int64(count)-1 > alloc.rangeVal.Max {
		return nil, fmt.Errorf("sequence range not enough, seq=%s period=%s count=%d", seqName, periodKey, count)
	}

	seqs := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		seqs = append(seqs, alloc.rangeVal.Current)
		alloc.rangeVal.Current++
	}

	return seqs, nil
}

func (s *CodeService) fetchRangeFromDB(ctx context.Context, seqName, periodKey string, stepHint int) (int64, int64, error) {
	var start, end int64

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var seqDef CodeSequence
		if err := tx.Where("seq_name = ?", seqName).First(&seqDef).Error; err != nil {
			return fmt.Errorf("load sequence definition failed: %w", err)
		}

		step := seqDef.Step
		if stepHint > step {
			step = stepHint
		}
		if step <= 0 {
			step = 100
		}

		var state CodeSequenceState
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("seq_name = ? AND period_key = ?", seqName, periodKey).
			First(&state).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			state = CodeSequenceState{
				SeqName:      seqName,
				PeriodKey:    periodKey,
				CurrentValue: seqDef.MinValue - 1,
			}
			if err := tx.Create(&state).Error; err != nil {
				// 可能并发插入冲突，重查一次
				if err2 := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("seq_name = ? AND period_key = ?", seqName, periodKey).
					First(&state).Error; err2 != nil {
					return fmt.Errorf("create/reload sequence state failed: %w / %v", err, err2)
				}
			} else {
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
					Where("id = ?", state.ID).
					First(&state).Error; err != nil {
					return err
				}
			}
		} else if err != nil {
			return err
		}

		start = state.CurrentValue + 1
		end = state.CurrentValue + int64(step)

		if start < seqDef.MinValue {
			start = seqDef.MinValue
		}
		if end > seqDef.MaxValue {
			return fmt.Errorf("sequence exceeded max value, seq=%s max=%d", seqName, seqDef.MaxValue)
		}

		if err := tx.Model(&CodeSequenceState{}).
			Where("id = ?", state.ID).
			Update("current_value", end).Error; err != nil {
			return err
		}

		return nil
	})

	return start, end, err
}
