package book

type CreateBookInput struct {
	Title         string `json:"judul" form:"judul" binding:"required,min=2,max=255"`
	Author        string `json:"penulis" form:"penulis" binding:"required,min=2,max=255"`
	Publisher     string `json:"penerbit" form:"penerbit" binding:"required,min=2,max=255"`
	PublishedYear int    `json:"tahun_terbit" form:"tahun_terbit" binding:"required,gte=0,lte=3000"`
	Stock         int    `json:"jumlah_stok" form:"jumlah_stok" binding:"required,gte=0"`
}

type UpdateBookInput struct {
	Title         string `json:"judul" form:"judul" binding:"required,min=2,max=255"`
	Author        string `json:"penulis" form:"penulis" binding:"required,min=2,max=255"`
	Publisher     string `json:"penerbit" form:"penerbit" binding:"required,min=2,max=255"`
	PublishedYear int    `json:"tahun_terbit" form:"tahun_terbit" binding:"required,gte=0,lte=3000"`
	Stock         int    `json:"jumlah_stok" form:"jumlah_stok" binding:"required,gte=0"`
}

type ListBooksFilter struct {
	Search string
	Limit  int
	Offset int
}
