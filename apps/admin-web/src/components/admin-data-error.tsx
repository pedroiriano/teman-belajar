export function AdminDataError({ error, status }: { error: string; status?: number }) {
  return <div className="admin-page"><section className="admin-card border-rose-500 p-6" role="alert"><h1 className="text-lg font-bold">Data belum dapat dimuat</h1><p className="mt-2">{status === 401 || status === 403 ? "Sesi berakhir atau akses tidak tersedia. Masuk ulang untuk memuat data akun Anda." : error}</p><p className="mt-2 admin-page-copy">Gunakan tombol Perbarui data setelah layanan tersedia. Data yang gagal dimuat tidak dihitung sebagai nol.</p></section></div>;
}
