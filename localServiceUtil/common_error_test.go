package localServiceUtil

import (
	"fmt"
	"sync"
	"testing"
)

func TestCommonError(t *testing.T) {
	// 测试创建新的CommonError
	err := NewCommonError(1001, "test error", "TEST_ERROR")
	if err.GetErrCode() != 1001 || err.Error() != "test error" || err.GetOutErrCode() != "TEST_ERROR" {
		t.Errorf("NewCommonError failed: got %v, want ErrCode=1001, ErrMsg=test error, OutErrCode=TEST_ERROR", err)
	}

	// 测试Error接口实现
	if err.Error() != "test error" {
		t.Errorf("Error() failed: got %v, want test error", err.Error())
	}

	// 测试GetOutErrCode
	if err.GetOutErrCode() != "TEST_ERROR" {
		t.Errorf("GetOutErrCode() failed: got %v, want TEST_ERROR", err.GetOutErrCode())
	}

	// 测试GetErrCode
	if err.GetErrCode() != 1001 {
		t.Errorf("GetErrCode() failed: got %v, want 1001", err.GetErrCode())
	}
}

func TestErrorDetails_Concurrent(t *testing.T) {
	errorDetails := NewErrorDetails()
	var wg sync.WaitGroup
	concurrentWriters := 100
	iterations := 1000

	// 并发写入测试
	wg.Add(concurrentWriters)
	for i := 0; i < concurrentWriters; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				key := fmt.Sprintf("key_%d_%d", id, j)
				errorDetails.AddError(key, int32(id), fmt.Sprintf("error_%d", j))
			}
		}(i)
	}

	// 并发读取测试
	wg.Add(concurrentWriters)
	for i := 0; i < concurrentWriters; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				errorDetails.HasError()
			}
		}()
	}

	wg.Wait()

	// 验证结果
	if !errorDetails.HasError() {
		t.Error("Expected errors to be present after concurrent writes")
	}
}

func TestErrorDetails_AddError(t *testing.T) {
	errorDetails := NewErrorDetails()

	// 测试添加单个错误
	errorDetails.AddError("test_key", 1001, "test error")
	if !errorDetails.HasError() {
		t.Error("Expected error to be present after AddError")
	}

	// 测试添加多个错误
	errorDetails.AddError("test_key2", 1002, "test error 2")
	if !errorDetails.HasError() {
		t.Error("Expected errors to be present after multiple AddError calls")
	}
}

func TestConvertErrorDetails2Error(t *testing.T) {
	// 测试空错误列表
	if err := ConvertErrorDetails2Error(); err != nil {
		t.Errorf("Expected nil error for empty error details list, got %v", err)
	}

	// 测试单个错误详情
	errorDetails := NewErrorDetails()
	errorDetails.AddError("test_key", 1001, "test error")

	err := ConvertErrorDetails2Error(errorDetails)
	if err == nil {
		t.Error("Expected non-nil error for non-empty error details")
	}

	// 测试多个错误详情
	errorDetails2 := NewErrorDetails()
	errorDetails2.AddError("test_key2", 1002, "test error 2")

	err = ConvertErrorDetails2Error(errorDetails, errorDetails2)
	if err == nil {
		t.Error("Expected non-nil error for multiple error details")
	}
}

func TestErrorDetails_ConcurrentReadWrite(t *testing.T) {
	errorDetails := NewErrorDetails()
	var wg sync.WaitGroup
	concurrentOps := 100
	iterations := 1000

	// 并发读写测试
	wg.Add(concurrentOps * 2) // 读写各100个goroutine

	// 启动写入goroutine
	for i := 0; i < concurrentOps; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				key := fmt.Sprintf("write_key_%d_%d", id, j)
				errorDetails.AddError(key, int32(id), fmt.Sprintf("write_error_%d", j))
			}
		}(i)
	}

	// 启动读取goroutine
	for i := 0; i < concurrentOps; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				errorDetails.HasError()
			}
		}()
	}

	wg.Wait()

	// 验证最终状态
	if !errorDetails.HasError() {
		t.Error("Expected errors to be present after concurrent read/write operations")
	}
}
