package shuAnggota

type ViewSHU struct {
	ID         int     `json:"id_shu"`
	NamaSHU    string  `json:"nama_shu"`
	Persentase float64 `json:"persentase"`
}

type SimpananRequestStruct struct {
	TanggalTransaksi string  `json:"tanggal_transaksi"`
	KodeTransaksi    string  `json:"kode_transaksi"`
	JumlahBayar      float64 `json:"jumlah_bayar"`
	UserID           string  `json:"user_id"`
}


type HasilUsahaRequest struct {
	TanggalPendapatan string  `json:"tanggal_pendapatan"`
	NamaSumber        string  `json:"nama_sumber"`
	TotalPendapatan   float64 `json:"total_pendapatan"`
}


type SHUResponseTahunan struct {
	Message      string            `json:"message"`
	TotalSHU     float64           `json:"total_shu"`
	PeriodeAwal  string            `json:"periode_awal"`
	PeriodeAkhir string            `json:"periode_akhir"`
	Data         []SHUResponseUserTahunan `json:"data"`
}

type SHUResponseUserTahunan struct {
	IDUser          int     `json:"id_user"`
	TotalSHUTahunan float64 `json:"total_shu_tahunan"`
	PeriodeStart    string  `json:"periode_start"`
	PeriodeEnd      string  `json:"periode_end"`
	SHUAnggota      float64 `json:"shu_anggota"`
	Jenis           string  `json:"jenis"` // contoh: "jasa modal anggota" atau "dana cadangan"
}

type PembagianItem struct {
    IDSHUTotal int     `json:"IDSHUTotal"`
    IDSHU      int     `json:"IDSHU"`
    NamaSHU    string  `json:"NamaSHU"`
    Persentase float64 `json:"Persentase"`
    JumlahSHU  float64 `json:"JumlahSHU"`
}

type AddHasilUsahaResponse struct {
    Message   string          `json:"Message"`
    TotalSHU  float64         `json:"TotalSHU"`
    Pembagian []PembagianItem `json:"Pembagian"`
}

type SHUPembagianItem2 struct {
	IDSHUTotal int64
	IDSHU      int
	NamaSHU    string
	Persentase float64
	JumlahSHU  float64
}

// // MemberSHU represents the SHU calculation for each member
type MemberSHU struct {
	IDUser         int
	NamaLengkap    string
	Simpanan       float64
	RValue         float64
	MValue         int
	JumlahHUHarian float64
}

type SHUPendapatanRequest struct {
	TanggalPendapatan string  `json:"tanggal_pendapatan"`
	NamaSumber        string  `json:"nama_sumber"`
	TotalPendapatan   float64 `json:"total_pendapatan"`
}

// Response untuk per-user
type SHUResponseUser struct {
	IDUser          int     `json:"id_user"`
	TotalSHUTahunan float64 `json:"total_shu_tahunan"`
	PeriodeStart    string  `json:"periode_start"`
	PeriodeEnd      string  `json:"periode_end"`
	SHUAnggota      float64 `json:"shu_anggota"`
}

// SHUResponse2 represents the overall response with total and per member calculations
type SHUResponse2 struct {
	TotalSHU   float64
	Pembagian  []SHUPembagianItem2
	SHUAnggota []MemberSHU
	Message    string
}

type GetSHUData2 struct {
	TanggalPendapatan string  `json:"tanggal_pendapatan"`
	NamaPendapatan    string  `json:"nama_pendapatan"`
	TotalPendapatan   float64 `json:"total_pendapatan"`
	Status			  string  `json:"status"`
	// TotalSHU          float64 `json:"total_hu"`
}

type ShuTahunanStruct struct {
	PeriodeAwal     string  `json:"periode_awal"`
	PeriodeAkhir    string  `json:"periode_akhir"`
	NamaPendapatan  string  `json:"nama_pendapatan"`
	TotalPendapatan float64 `json:"total_pendapatan"`
	NamaApproval	string  `json:"nama_approval"`
	Email			string	`json:"email"`
}

type ViewSHUByUserStruct2 struct {
	IDUser            int     `json:"id_user"`
	TanggalPendapatan string  `json:"tanggal_pendapatan"`
	Simpanan_user     float64 `json:"simpanan_user"`
	SimpananKoperasi  float64 `json:"simpanan_koperasi"`
	MValue            int     `json:"m_value"`
	NValue            int     `json:"n_value"`
	RasioSimpanan     float64 `json:"rasio_simpanan"`
	HasilUsaha        float64 `json:"hasil_usaha"`
	JumlahSHU         float64 `json:"jumlah_shu"`
}

// SHUCadanganTotal merepresentasikan total jumlah_shu per user
type SHUCadanganTotal struct {
    IDUser        int     `json:"id_user"`
    TotalJumlahSHU float64 `json:"total_jumlah_shu"`
}

// SHUCadanganDetail merepresentasikan detail transaksi SHU cadangan per tahun per user
type SHUCadanganDetail struct {
    ID            int     `json:"id"`
    IDUser        int     `json:"id_user"`
    IDSHUTotal    int     `json:"id_shu_total"`
    PeriodeStart  string  `json:"periode_start"`
    PeriodeEnd    string  `json:"periode_end"`
    NamaPendapatan string `json:"nama_pendapatan"`
    JumlahSHU     float64 `json:"jumlah_shu"`
}


type SHUPerUser struct {
	IDUser      int      `json:"id_user"`
	TotalSHU    float64  `json:"total_shu"`
	DetailUsaha []Detail `json:"detail_usaha"`
}
type Detail struct {
	Tanggal   string  `json:"tanggal"`
	NamaUsaha string  `json:"nama_usaha"`
	SHUUsaha  float64 `json:"shu_usaha"`
}

// Konfigurasi kecil: prosentase pendapatan yang dialokasikan untuk SHU jasa.
// Sesuaikan bila perlu.
const shuJasaPercent = 0.40

