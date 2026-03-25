package services

import (
	"context"
	conditionpb "letgo/proto"
)

type EvaluateService struct {
	conditionpb.ConditionServiceServer
}

func NewEvaluateService() *EvaluateService {
	return &EvaluateService{}
}

func (s *EvaluateService) Evaluate(_ context.Context, req *conditionpb.ConditionRequest) (*conditionpb.ConditionResponse, error) {
	// Example condition: return true only when the request is enabled and number is positive.
	result := req.GetEnabled() && req.GetNumber() > 0
	return &conditionpb.ConditionResponse{Result: result}, nil
}
