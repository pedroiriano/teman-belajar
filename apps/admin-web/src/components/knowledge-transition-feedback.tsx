export function KnowledgeTransitionFeedback({ error }: { error: string }) {
  if (!error) return null;
  return (
    <div role="alert" className="rounded-xl border border-rose-300 bg-rose-50 p-3 text-sm text-rose-800 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-300">
      <p className="font-bold">Status belum berhasil diubah</p>
      <p className="mt-1 break-words">{error}</p>
      <p className="mt-2 text-xs">Tidak ada perubahan yang dikonfirmasi. Coba lagi, atau tutup dialog dan perbarui data untuk memeriksa status serta sesi Anda.</p>
    </div>
  );
}
