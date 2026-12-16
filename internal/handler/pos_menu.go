package handler

import "landing-page-pkl/internal/model"

type categoryResponse struct {
	ID     int64  `json:"id"`
	Nama   string `json:"nama"`
	Urutan int    `json:"urutan"`
}

type optionResponse struct {
	ID       int64  `json:"id"`
	Nama     string `json:"nama"`
	Tambahan int64  `json:"tambahan"`
}

type optionGroupResponse struct {
	ID        int64            `json:"id"`
	Nama      string           `json:"nama"`
	Wajib     bool             `json:"wajib"`
	MaksPilih int              `json:"maks_pilih"`
	Options   []optionResponse `json:"options"`
}

type menuItemResponse struct {
	ID          int64                 `json:"id"`
	KategoriID  int64                 `json:"kategori_id"`
	Kategori    string                `json:"kategori"`
	Nama        string                `json:"nama"`
	Deskripsi   string                `json:"deskripsi"`
	Harga       int64                 `json:"harga"`
	Station     string                `json:"station"`
	Gambar      string                `json:"gambar"`
	PunyaGambar bool                  `json:"punya_gambar"`
	Tersedia    bool                  `json:"tersedia"`
	Aktif       bool                  `json:"aktif"`
	Groups      []optionGroupResponse `json:"groups"`
}

type tableResponse struct {
	ID        int64  `json:"id"`
	Nomor     string `json:"nomor"`
	Kapasitas int    `json:"kapasitas"`
}

type menuResponse struct {
	Categories []categoryResponse `json:"categories"`
	Items      []menuItemResponse `json:"items"`
	Tables     []tableResponse    `json:"tables"`
}

func buildMenuResponse(data model.MenuData) menuResponse {
	kategori := make(map[int64]string, len(data.Categories))
	for _, category := range data.Categories {
		kategori[category.ID] = category.Nama
	}

	out := menuResponse{
		Categories: make([]categoryResponse, 0, len(data.Categories)),
		Items:      make([]menuItemResponse, 0, len(data.Items)),
		Tables:     make([]tableResponse, 0, len(data.Tables)),
	}

	for _, category := range data.Categories {
		out.Categories = append(out.Categories, categoryResponse{
			ID:     category.ID,
			Nama:   category.Nama,
			Urutan: category.Urutan,
		})
	}

	for _, detail := range data.Items {
		item := menuItemResponse{
			ID:          detail.Item.ID,
			KategoriID:  detail.Item.CategoryID,
			Kategori:    kategori[detail.Item.CategoryID],
			Nama:        detail.Item.Nama,
			Deskripsi:   detail.Item.Deskripsi,
			Harga:       detail.Item.Harga,
			Station:     detail.Item.Station,
			Gambar:      detail.Item.GambarSrc(),
			PunyaGambar: detail.Item.GambarAda,
			Tersedia:    detail.Item.Tersedia,
			Aktif:       detail.Item.Aktif,
			Groups:      make([]optionGroupResponse, 0, len(detail.Groups)),
		}
		for _, group := range detail.Groups {
			groupOut := optionGroupResponse{
				ID:        group.Group.ID,
				Nama:      group.Group.Nama,
				Wajib:     group.Group.Wajib,
				MaksPilih: group.Group.MaksPilih,
				Options:   make([]optionResponse, 0, len(group.Options)),
			}
			for _, option := range group.Options {
				groupOut.Options = append(groupOut.Options, optionResponse{
					ID:       option.ID,
					Nama:     option.Nama,
					Tambahan: option.TambahanHarga,
				})
			}
			item.Groups = append(item.Groups, groupOut)
		}
		out.Items = append(out.Items, item)
	}

	for _, table := range data.Tables {
		out.Tables = append(out.Tables, tableResponse{
			ID:        table.ID,
			Nomor:     table.Nomor,
			Kapasitas: table.Kapasitas,
		})
	}

	return out
}
