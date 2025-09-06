package db

const (
	USER_SELECT_ID_BY_NAME          = "SELECT `id` FROM `user` WHERE `name` =?"
	USER_INSERT_NAME_PASSWORD       = "INSERT INTO `user` (`name`, `password`) VALUES (?,?)"
	USER_SELECT_ID_PASSWORD_BY_NAME = "SELECT `id`, `password` FROM `user` WHERE `name` =?"
	USER_SELECT_ALL_BY_ID           = "SELECT `name`, `email`, `phone`, `signup_at`, `last_active_at`, `status` FROM `user` WHERE `id` =?"
)

const (
	FILE_INSERT_META         = "INSERT INTO `filemeta` (`sha1`, `name`, `addr`, `size`) VALUES (?,?,?,?)"
	FILE_UPDATE_META         = "UPDATE `filemeta` SET `name`=?, `addr`=? WHERE `sha1`=? AND `status`=?"
	FILE_SELECT_META         = "SELECT `sha1`, `name`, `size`, `addr`, `create_at` FROM `filemeta` WHERE `sha1`=? AND `status`=?"
	FILE_SELECT_META_BY_ID   = "SELECT `sha1`, `name`, `size`, `addr`, `create_at` FROM `filemeta` WHERE `id`=? AND `status`=?"
	FILE_SELECT_ID_BY_SHA1   = "SELECT `id` FROM `filemeta` WHERE `sha1`=? AND `status`=?"
	FILE_FALSE_DELETE_META   = "UPDATE `filemeta` SET `status`=? WHERE `sha1`=?"
	FILE_SELECT_META_BY_PAGE = "SELECT `sha1`, `name`, `size`, `addr`, `create_at` FROM `filemeta` WHERE `status`=? AND `create_at`<? ORDER BY `create_at` DESC LIMIT ?"
)

const (
	UFILE_INSERT              = "INSERT INTO `user_file` (`user_id`, `file_sha1`, `user_name`, `file_name`, `file_size`) VALUES (?, ?, ?, ?, ?)"
	UFILE_SELECT_META_BY_PAGE = "SELECT `id`, `file_sha1`, `file_name`, `file_size`, `upload_at` FROM `user_file` WHERE `user_id`=? AND `status`=? AND `upload_at`<=? AND `id`<? ORDER BY `upload_at` DESC LIMIT ?"
	// UFILE_SELECT_STATUS_BY_SHA1 = "SELECT `status` FROM `user_file` WHERE `file_sha1`=? AND `user_id`=?"
	UFILE_SELECT_META_BY_TUPLE = "SELECT `id`, `file_sha1`, `file_name`, `file_size`, `status`, `upload_at` FROM `user_file` WHERE `file_sha1`=? AND `user_id`=? AND `file_name`=?"
	UFILE_FALSE_DELETE_META    = "UPDATE `user_file` SET `status`=? WHERE `file_sha1`=? AND `user_id`=? AND `file_name`=?"
	UFILE_UPDATE_META          = "UPDATE `user_file` SET `file_name`=? WHERE `file_sha1`=? AND `user_id`=? AND `file_name`=?"
	UFILE_UPDATE_STATUS        = "UPDATE `user_file` SET `status`=? WHERE `file_sha1`=? AND `user_id`=? AND `file_name`=?"
)
