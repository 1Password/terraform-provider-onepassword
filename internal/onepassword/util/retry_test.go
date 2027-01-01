package util

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRetry404UntilCondition(t *testing.T) {
	tests := map[string]struct {
		operation       func() (bool, error)
		expectedErr     string
		expectedRetries int
	}{
		"should succeed immediately when condition is met": {
			operation: func() (bool, error) {
				return true, nil
			},
			expectedErr:     "",
			expectedRetries: 1,
		},
		"should succeed after retrying on 404": {
			operation: func() func() (bool, error) {
				attempt := 0
				return func() (bool, error) {
					attempt++
					if attempt < 3 {
						return false, errors.New("status 404: item not found")
					}
					return true, nil
				}
			}(),
			expectedErr:     "",
			expectedRetries: 3,
		},
		"should return 404 error after max retries": {
			operation: func() (bool, error) {
				return false, errors.New("status 404: item not found")
			},
			expectedErr:     "status 404: item not found",
			expectedRetries: 5,
		},
		"should return non-retryable error immediately": {
			operation: func() (bool, error) {
				return false, errors.New("status 500: internal server error")
			},
			expectedErr:     "status 500: internal server error",
			expectedRetries: 1,
		},
		"should retry on condition not met": {
			operation: func() func() (bool, error) {
				attempt := 0
				return func() (bool, error) {
					attempt++
					if attempt < 3 {
						return false, fmt.Errorf("condition not met: item version does not match")
					}
					return true, nil
				}
			}(),
			expectedErr:     "",
			expectedRetries: 3,
		},
		"should return condition not met error after max retries": {
			operation: func() (bool, error) {
				return false, fmt.Errorf("condition not met: item version does not match")
			},
			expectedErr:     "condition not met: item version does not match",
			expectedRetries: 5,
		},
		"should return fallback error when condition not met with no error": {
			operation: func() (bool, error) {
				return false, nil // Condition not met, no error (fallback case)
			},
			expectedErr:     "condition not met",
			expectedRetries: 5,
		},
	}

	for description, test := range tests {
		t.Run(description, func(t *testing.T) {
			attempts := 0
			originalOp := test.operation

			// Wrap operation to count attempts
			operation := func() (bool, error) {
				attempts++
				return originalOp()
			}

			err := Retry404UntilCondition(context.Background(), operation)

			// Check error
			if test.expectedErr == "" {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", test.expectedErr)
				} else if !strings.Contains(err.Error(), test.expectedErr) {
					t.Errorf("Expected error containing '%s', got: %v", test.expectedErr, err)
				}
			}

			// Check retry attempts
			if attempts != test.expectedRetries {
				t.Errorf("Expected %d retry attempts, got %d", test.expectedRetries, attempts)
			}
		})
	}
}

func TestRetryOnConflict(t *testing.T) {
	tests := map[string]struct {
		operation       func() error
		refreshVersion  func() error
		expectedErr     string
		expectedRetries int
		expectedRefresh int
	}{
		"should succeed immediately when no error": {
			operation: func() error {
				return nil
			},
			refreshVersion:  nil,
			expectedErr:     "",
			expectedRetries: 1,
			expectedRefresh: 0,
		},
		"should succeed after retrying on 409": {
			operation: func() func() error {
				attempt := 0
				return func() error {
					attempt++
					if attempt < 3 {
						return errors.New("status 409: Conflict")
					}
					return nil
				}
			}(),
			refreshVersion:  nil,
			expectedErr:     "",
			expectedRetries: 3,
			expectedRefresh: 0,
		},
		"should return generic error after max retries on 409": {
			operation: func() error {
				return errors.New("status 409: Conflict")
			},
			refreshVersion:  nil,
			expectedErr:     "status 409: Conflict",
			expectedRetries: 5,
			expectedRefresh: 0,
		},
		"should return non-retryable error immediately": {
			operation: func() error {
				return errors.New("status 500: internal server error")
			},
			refreshVersion:  nil,
			expectedErr:     "status 500: internal server error",
			expectedRetries: 1,
			expectedRefresh: 0,
		},

		"should retry on different 409 error formats": {
			operation: func() func() error {
				attempt := 0
				return func() error {
					attempt++
					if attempt < 2 {
						return errors.New("conflict error")
					}
					return nil
				}
			}(),
			refreshVersion:  nil,
			expectedErr:     "",
			expectedRetries: 2,
			expectedRefresh: 0,
		},
	}

	for description, test := range tests {
		t.Run(description, func(t *testing.T) {
			attempts := 0
			refreshCalls := 0
			originalOp := test.operation

			// Wrap operation to count attempts
			operation := func() error {
				attempts++
				return originalOp()
			}

			err := RetryOnConflict(context.Background(), operation)

			// Check error
			if test.expectedErr == "" {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", test.expectedErr)
				} else if !strings.Contains(err.Error(), test.expectedErr) {
					t.Errorf("Expected error containing '%s', got: %v", test.expectedErr, err)
				}
			}

			// Check retry attempts
			if attempts != test.expectedRetries {
				t.Errorf("Expected %d retry attempts, got %d", test.expectedRetries, attempts)
			}

			// Check refreshVersion calls
			if refreshCalls != test.expectedRefresh {
				t.Errorf("Expected %d refreshVersion calls, got %d", test.expectedRefresh, refreshCalls)
			}
		})
	}
}

func TestRetryOnServiceUnavailable(t *testing.T) {
	originalBackoff := serviceUnavailableBackoff
	serviceUnavailableBackoff = func(int) time.Duration { return 0 }
	t.Cleanup(func() { serviceUnavailableBackoff = originalBackoff })

	unavailable := errors.New("authentication error: unexpected status code in response: 503 Service Unavailable")

	tests := map[string]struct {
		operation       func() error
		expectedErr     string
		expectedRetries int
	}{
		"should succeed immediately when no error": {
			operation:       func() error { return nil },
			expectedErr:     "",
			expectedRetries: 1,
		},
		"should succeed after retrying on 503": {
			operation: func() func() error {
				attempt := 0
				return func() error {
					attempt++
					if attempt < 3 {
						return unavailable
					}
					return nil
				}
			}(),
			expectedErr:     "",
			expectedRetries: 3,
		},
		"should return 503 error after max retries": {
			operation:       func() error { return unavailable },
			expectedErr:     "503 Service Unavailable",
			expectedRetries: 5,
		},
		"should return non-retryable error immediately": {
			operation: func() error {
				return errors.New("authentication error: unexpected status code in response: 401 Unauthorized")
			},
			expectedErr:     "401 Unauthorized",
			expectedRetries: 1,
		},
		"should not retry a bare 503 in unrelated text": {
			operation: func() error {
				return errors.New("item 503abc not found")
			},
			expectedErr:     "item 503abc not found",
			expectedRetries: 1,
		},
	}

	for description, test := range tests {
		t.Run(description, func(t *testing.T) {
			attempts := 0
			operation := func() error {
				attempts++
				return test.operation()
			}

			err := RetryOnServiceUnavailable(context.Background(), operation)

			if test.expectedErr == "" {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			} else if err == nil {
				t.Errorf("Expected error containing '%s', got nil", test.expectedErr)
			} else if !strings.Contains(err.Error(), test.expectedErr) {
				t.Errorf("Expected error containing '%s', got: %v", test.expectedErr, err)
			}

			if attempts != test.expectedRetries {
				t.Errorf("Expected %d retry attempts, got %d", test.expectedRetries, attempts)
			}
		})
	}
}

func TestCalculateServiceUnavailableBackoff(t *testing.T) {
	tests := map[int]struct {
		min time.Duration
		max time.Duration
	}{
		0: {min: 1 * time.Second, max: 2 * time.Second},
		1: {min: 2 * time.Second, max: 3 * time.Second},
		2: {min: 4 * time.Second, max: 5 * time.Second},
		3: {min: 8 * time.Second, max: 9 * time.Second},
		4: {min: 8 * time.Second, max: 9 * time.Second},
	}

	for attempt, bounds := range tests {
		t.Run(fmt.Sprintf("attempt %d", attempt), func(t *testing.T) {
			for range 20 {
				delay := calculateServiceUnavailableBackoff(attempt)
				if delay < bounds.min || delay >= bounds.max {
					t.Fatalf("Expected delay in [%v, %v), got %v", bounds.min, bounds.max, delay)
				}
			}
		})
	}
}
