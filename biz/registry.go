package biz

import (
	"context"
	"fmt"

	"mes/codesys"
)

type BusinessType interface {
	BizType() string
	BizName() string
	Template() string
	SeqName() string
	ResetCycle() string
	Remark() string
	Vars() map[string]any
}

type Registry struct {
	svc       *codesys.CodeService
	defaults  map[string]BusinessType
}

func NewRegistry(svc *codesys.CodeService) *Registry {
	return &Registry{
		svc:      svc,
		defaults: make(map[string]BusinessType),
	}
}

func (r *Registry) Register(b BusinessType) error {
	if b == nil {
		return fmt.Errorf("business type is nil")
	}

	bizType := b.BizType()
	if bizType == "" {
		return fmt.Errorf("bizType is required")
	}

	r.defaults[bizType] = b
	return nil
}

func (r *Registry) EnsureDefaults(ctx context.Context) error {
	for _, b := range r.defaults {
		if err := r.ensureBusiness(ctx, b); err != nil {
			return err
		}
	}
	return nil
}

func (r *Registry) ensureBusiness(ctx context.Context, b BusinessType) error {
	seq := &codesys.CodeSequence{
		SeqName:    b.SeqName(),
		Step:       100,
		MinValue:   1,
		MaxValue:   99999999,
		ResetCycle: b.ResetCycle(),
	}
	if err := r.svc.EnsureSequence(ctx, seq); err != nil {
		return fmt.Errorf("ensure sequence for %s failed: %w", b.BizType(), err)
	}

	rule := &codesys.CodeRule{
		BizType:      b.BizType(),
		BizName:      b.BizName(),
		Template:     b.Template(),
		SeqName:      b.SeqName(),
		ResetCycle:   b.ResetCycle(),
		EnableStatus: 1,
		Remark:       b.Remark(),
	}
	if err := r.svc.EnsureRule(ctx, rule); err != nil {
		return fmt.Errorf("ensure rule for %s failed: %w", b.BizType(), err)
	}

	return nil
}

func (r *Registry) Get(bizType string) (BusinessType, bool) {
	b, ok := r.defaults[bizType]
	return b, ok
}

func (r *Registry) List() []BusinessType {
	list := make([]BusinessType, 0, len(r.defaults))
	for _, b := range r.defaults {
		list = append(list, b)
	}
	return list
}

type SimpleBusiness struct {
	bizType    string
	bizName    string
	template   string
	seqName    string
	resetCycle string
	remark     string
	vars       map[string]any
}

func NewSimpleBusiness(bizType, bizName, template, seqName, resetCycle, remark string, vars map[string]any) *SimpleBusiness {
	if vars == nil {
		vars = make(map[string]any)
	}
	return &SimpleBusiness{
		bizType:    bizType,
		bizName:    bizName,
		template:   template,
		seqName:    seqName,
		resetCycle: resetCycle,
		remark:     remark,
		vars:       vars,
	}
}

func (s *SimpleBusiness) BizType() string    { return s.bizType }
func (s *SimpleBusiness) BizName() string      { return s.bizName }
func (s *SimpleBusiness) Template() string     { return s.template }
func (s *SimpleBusiness) SeqName() string      { return s.seqName }
func (s *SimpleBusiness) ResetCycle() string  { return s.resetCycle }
func (s *SimpleBusiness) Remark() string      { return s.remark }
func (s *SimpleBusiness) Vars() map[string]any { return s.vars }
