package response

// Responser defines the behavior for any API response object.
type Responser interface {
    GetMessage() string
    HasError() bool
    GetData() any
}

// (The APIResponse struct would implement the Responser interface)
func (r APIResponse) GetMessage() string {
    return r.Message
}

func (r APIResponse) HasError() bool {
    return r.Error != nil
}

func (r APIResponse) GetData() any {
    return r.Data
}
