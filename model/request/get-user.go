// model/request/get-user.go
package request

type GetUserRequest struct {
	ID int `uri:"id" binding:"required"`
}
