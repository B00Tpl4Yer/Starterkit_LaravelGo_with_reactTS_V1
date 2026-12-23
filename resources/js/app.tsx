import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/react';
import { applyStoredTheme } from '@/hooks/useTheme';
import { swal } from '@/lib/swal';

if (typeof window !== 'undefined') {
    applyStoredTheme();

    router.on('networkError', (event) => {
        event.preventDefault();
        void swal.error('Koneksi jaringan terputus. Periksa koneksi internet Anda lalu coba kembali.');
    });

    router.on('httpException', (event) => {
        if (event.detail.response.headers['x-csrf-error'] === 'token-mismatch') {
            event.preventDefault();
            void swal.warning('Sesi keamanan kedaluwarsa. Muat ulang halaman lalu coba kembali.');
        }
    });
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#0f5c4d',
    },
});
