# FILE SERVER API

为服务器开发的静态文件系统。

## API文档

### 文件系统

主域名 https://mltd.ecs32.top
- /filelist


    - POST
        - 参数：
            - fileType:mp3
        - 返回值
            - FileNo: 23
            - createdAt: 1543509878
            - fileId: "5c001776421aa92da962fa2c"
            - fileName: "IMG_3252.PNG"
            - filetype: "png"
            - hashId: "d9f25b4f5dfdf1d9e23e85f2dc4e368e"
            - modifiedAt: 1543509878
            - relativePath: "/"
            - src: "/5c001776421aa92da962fa2c__IMG_3252.PNG" 
    - GET
        - "FileNo": 1,
        - "fileName": "DkTFZgzUwAEzg1j.jpg",
        - "fileId": "5bddd247421aa966cb625f42",
        - "hashId": "58ea7605cf9598bd562bb47a8b5c716a",
        - "createdAt": 1541263943,
        - "modifiedAt": 1541263943,
        - "relativePath": "/",
        - "src": "/5bddd247421aa966cb625f42__DkTFZgzUwAEzg1j.jpg",
        - "filetype": "jpg"
        
- /nekofile/:fileid/*size


    - GET
        - 参数： fileid(路径中)
        - 返回值 文件本身
        

- /upload


    - POST
        - 参数： 
            - name
            - email
            - relativePath
            - base64文件
        - 返回值
            - router: '文件相对路径列表'
            - file_md5_list: 文件md5值列表
            - psy_path_list: 文件物理地址列表
            - message: 上传成功的信息
    
- /fix: 写入该路径下所有子目录中， 相应文件类型的文件进入文件数据库中。并更改文件名称。


    - POST
        - 参数： 
            - userpath
            - filetype:mp3
        - 返回值
            - error: 错误信息
            - success: true

- /ecs-music 音乐类查询


    - POST
        - 参数： 
            - SongName
        - 返回值
            - albumid: "34526365"
            - arranger: "藤永龍太郎 (Elements Garden)"
            - artist: "Poppin'Party"
            - composer: " 上松范康(Elements Garden)"
            - musicNo: 3
            - songid: "405372286"
            - songname: "Yes! BanG_Dream!"
            - lrc: "歌词文本"

- /ecs-music-create 增加音乐信息


    - POST
        - 参数：
            - MusicNo: 0,
            - SongId:
            - SongName:,
            - AlbumId: '',
            - Composer: ,
            - Arranger: ,
            - Artist: ,
            - Lrc: 
        - 返回值
            - success: true
            - ERROR

## Version: 0.2.0 20200222
- Finish Tag System

## Version: 0.1.0beta 20191207

- Song Info System

## Version: 0.0.5beta 20191129ver

- File Type Classification
- File Type Inquiry
- Go Mod 

## Version: 0.0.1beta 20181103ver

- Fundamental Indexing and upload.

## References

- [This Article by EDDYCJY](https://github.com/EDDYCJY/blog/blob/master/golang/gin/2018-05-27-Gin%E5%AE%9E%E8%B7%B5-%E8%BF%9E%E8%BD%BD%E5%8D%81%E4%BA%8C-%E4%BC%98%E5%8C%96%E9%85%8D%E7%BD%AE%E7%BB%93%E6%9E%84%E5%8F%8A%E5%AE%9E%E7%8E%B0%E5%9B%BE%E7%89%87%E4%B8%8A%E4%BC%A0.md)