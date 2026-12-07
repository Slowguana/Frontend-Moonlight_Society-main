package service

import (
	"context"
	"fmt"
	"slices"

	"github.com/rs/zerolog/log"
	cloudresourcemanager "google.golang.org/api/cloudresourcemanager/v1beta1"
)

type IAMService struct {
	crmService *cloudresourcemanager.Service
	// The resource (e.g., project ID) on which IAM operations are performed.
	projectID string
}

func NewIAMService(
	projectID string,
	resourceManager *cloudresourcemanager.Service,
) (*IAMService, error) {
	return &IAMService{
		crmService: resourceManager,
		projectID:  projectID,
	}, nil
}

func (s *IAMService) GrantProjectRole(ctx context.Context, member, role string) error {
	resource := fmt.Sprintf("projects/%s", s.projectID)

	// 1. Get the current IAM policy for the resource (project).
	policy, err := s.crmService.Projects.GetIamPolicy(resource, &cloudresourcemanager.GetIamPolicyRequest{}).
		Context(ctx).
		Do()
	if err != nil {
		return fmt.Errorf("failed to get existing IAM policy: %w", err)
	}

	// 2. Modify the policy to add the new binding.
	// Check if the binding for this role already exists.
	found := false
	for _, binding := range policy.Bindings {
		if binding.Role == role {
			// Check if the member is already in the binding
			memberExists := slices.Contains(binding.Members, member)
			if !memberExists {
				// Add the new member to the existing role binding
				binding.Members = append(binding.Members, member)
			}
			found = true
			break
		}
	}

	// If no binding exists for the role, create a new one.
	if !found {
		policy.Bindings = append(policy.Bindings, &cloudresourcemanager.Binding{
			Role:    role,
			Members: []string{member},
		})
	}

	// 3. Set the updated policy.
	log.Printf(
		"Applying policy update to project %s: Granting role %s to member %s",
		s.projectID,
		role,
		member,
	)

	setReq := &cloudresourcemanager.SetIamPolicyRequest{
		Policy: policy,
	}

	_, err = s.crmService.Projects.SetIamPolicy(resource, setReq).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to set updated IAM policy: %w", err)
	}

	log.Printf("Successfully granted role %s to member %s on project %s", role, member, s.projectID)
	return nil
}

func (s *IAMService) RevokeProjectRole(ctx context.Context, member, role string) error {
	resource := fmt.Sprintf("projects/%s", s.projectID)

	// 1. Get the current IAM policy for the resource (project).
	policy, err := s.crmService.Projects.GetIamPolicy(resource, &cloudresourcemanager.GetIamPolicyRequest{}).
		Context(ctx).
		Do()
	if err != nil {
		return fmt.Errorf("failed to get existing IAM policy: %w", err)
	}

	// 2. Modify the policy to add the new binding.
	// Check if the binding for this role already exists.
	found := false
	for _, binding := range policy.Bindings {
		if binding.Role == role {
			// Check if the member is already in the binding
			memberIdx := slices.Index(binding.Members, member)
			if memberIdx == -1 {
				return fmt.Errorf("Member doesn't exist in role, skipping")
			}
			binding.Members = append(binding.Members[:memberIdx], binding.Members[memberIdx+1:]...)
			found = true
			break
		}
	}

	// If no binding exists for the role, create a new one.
	if !found {
		return fmt.Errorf("Binding wasn't found for the role: %s", role)
	}

	// 3. Set the updated policy.
	log.Printf(
		"Applying policy update to project %s: Revoking role %s to member %s",
		s.projectID,
		role,
		member,
	)

	setReq := &cloudresourcemanager.SetIamPolicyRequest{
		Policy: policy,
	}

	_, err = s.crmService.Projects.SetIamPolicy(resource, setReq).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to set updated IAM policy: %w", err)
	}

	log.Printf("Successfully granted role %s to member %s on project %s", role, member, s.projectID)
	return nil
}
