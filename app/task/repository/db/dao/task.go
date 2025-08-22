package dao

import (
	"context"
	"gorm.io/gorm"
	"micro-todoListV2/app/task/repository/db/model"
	"micro-todoListV2/idl/pb"
)

type TaskDao struct {
	*gorm.DB
}

// NewTaskDao 通过这种方式让ctx贯穿整个链路
func NewTaskDao(ctx context.Context) *TaskDao {
	if ctx == nil {
		ctx = context.Background()
	}
	return &TaskDao{NewDBClient(ctx)}
}

func (dao *TaskDao) CreateTask(data *model.Task) error {
	return dao.Model(&model.Task{}).Create(&data).Error
}

func (dao *TaskDao) ListTaskByUserId(userId uint64, start, limit int) (r []*model.Task, count int64, err error) {
	err = dao.Model(&model.Task{}).Offset(start).Limit(limit).Where("uid=?", userId).Find(&r).Error
	if err != nil {
		return
	}
	err = dao.Model(&model.Task{}).Where("uid=?", userId).Count(&count).Error
	return
}

func (dao *TaskDao) GetTaskByTaskIdAndUserId(tId, uId uint64) (r *model.Task, err error) {
	err = dao.Model(&model.Task{}).Where("id=? AND uid=?", tId, uId).Find(&r).Error
	return
}

func (dao *TaskDao) UpdateTask(req *pb.TaskRequest) (err error) {
	var r *model.Task
	err = dao.Model(&model.Task{}).Where("id=? AND uid=?", req.Id, req.Uid).Find(&r).Error
	if err != nil {
		panic(err)
	}
	r.Title = req.Title
	r.Status = int(req.Status)
	r.Content = req.Content

	return dao.Save(&r).Error
}

func (dao *TaskDao) DeleteByTaskAndUserId(tId, uId uint64) (err error) {
	err = dao.Model(&model.Task{}).Where("id=? AND uid=?", tId, uId).Delete(&model.Task{}).Error
	return
}
