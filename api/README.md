### 短链接项目

1. 首先建表 sequence和short_url_map表
2. 搭建go-zero框架的骨架
3. 根据api生成模板代码
4. 生成model层的代码
   goctl model mysql datasource -url="root:123456@tcp(127.0.0.1:3306)/gozero" -table="sequence" -dir="./model"
5. 修改配置文件，mysql，redis。。。
   配置文件和配置结构体一定要对齐

服务流程
1. 根据长连接生成短链接
2. 响应短链接
3. 用户点击短链接，跳转到对应的长链接
