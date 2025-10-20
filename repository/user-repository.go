package repository

import (
	"database/sql"
	"erp-ku/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (ur *UserRepository) GetUserByUsername(username string) (model.User, error) {
	var user model.User
	// check user
	res := ur.db.Raw(`
	select 
		clientuserid,clientuserusername,clientuserrole,clientuserclientid,clientuserpassword,
		(case when clientuserusername = 'test' then '***' else clientname end) as clientname,
		clientuserclientlocationid,
		(case when clientuserusername = 'test' then '***' else clientlocationname end) as clientlocationname,
		clientuserlastlogin,clientusercontractprice,
		clientusercontractor,clientuserreceiptor,clientuserinvoice,clientuserreceipt,clientusertaxreceipt,clientusercallcenterfeedback,
		clientusergpshistory,clientusergpshistorytracking,clientusergpsproductivity,clientuserpermission
	from clientuser 
	left join client 
		on clientuserclientid  = clientid 
	left join clientlocation 
		on clientlocationid = clientuserclientlocationid 
	where clientuserusername = @username 
	and clientuseractive = '1'`,
		sql.Named("username", username)).Take(&user)
	if res.Error != nil {
		return user, res.Error
	}

	return user, nil
}
