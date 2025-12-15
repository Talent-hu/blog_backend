drop table if exists `users`;
create table `users`(
    id bigint auto_increment primary key comment '用户ID',
    username varchar(64) not null comment '账号',
    password varchar(255) not null comment '密码',
    email varchar(64) not null comment '邮箱',
    age int comment '年龄',
    gender tinyint comment '性别',
    mobile varchar(22) not null comment '电话号码',
    created_at timestamp default current_timestamp comment '创建时间',
    updated_at timestamp on update current_timestamp comment '更新时间'
)engine = InnoDB comment '用户表';


drop table if exists `posts`;
create table `posts`(
    id bigint auto_increment primary key comment '文章ID',
    title varchar(50) not null comment '标题',
    content varchar(2000) not null comment '文章内容',
    user_id bigint not null comment '作者ID',
    created_at timestamp default current_timestamp comment '创建时间',
    updated_at timestamp on update current_timestamp comment '更新时间'
)engine = InnoDB comment '文章表';


drop table if exists `comments`;
create table `comments`(
    id bigint auto_increment primary key comment '评论ID',
    content varchar(200) not null comment '评论内容',
    user_id bigint not null comment '评论用户ID',
    post_id bigint not null comment '评论文章ID',
    created_at timestamp default current_timestamp comment '创建时间',
    updated_at timestamp on update current_timestamp comment '更新时间'
)engine = InnoDB comment '评论表';