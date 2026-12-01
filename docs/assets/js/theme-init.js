// Sayfa çizilmeden önce temayı uygular (yanıp sönmeyi önler).
(function () {
  var t;
  try { t = localStorage.getItem('theme'); } catch (e) {}
  if (t === 'dark' || (t !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches)) document.documentElement.classList.add('dark');
})();
