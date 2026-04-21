create database go;
use go;
create table usuarios (
id int auto_increment primary key,
nome varchar(50) not null,
email varchar(50) not null
) engine=InnoDB;

create user 'golang'@'localhost' identified by 'golang';
grant all privileges on go.* to 'golang'@'localhost'