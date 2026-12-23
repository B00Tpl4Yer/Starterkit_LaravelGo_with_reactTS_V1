import Swal from 'sweetalert2';

export interface ConfirmOptions {
    title: string;
    text: string;
    confirmText?: string;
    cancelText?: string;
    tone?: 'primary' | 'danger';
}

const toast = Swal.mixin({
    toast: true,
    position: 'top-end',
    showConfirmButton: false,
    showCloseButton: true,
    timer: 4000,
    timerProgressBar: true,
    buttonsStyling: false,
    customClass: {
        popup: 'swal-kit-toast',
        title: 'swal-kit-toast-title',
        closeButton: 'swal-kit-close',
    },
    didOpen: (popupElement) => {
        popupElement.addEventListener('mouseenter', () => {
            Swal.stopTimer();
        });
        popupElement.addEventListener('mouseleave', () => {
            Swal.resumeTimer();
        });
    },
});

export const swal = {
    success(message: string) {
        return toast.fire({
            icon: 'success',
            title: message,
        });
    },

    error(message: string) {
        return Swal.fire({
            icon: 'error',
            title: 'Terjadi kesalahan',
            text: message,
            confirmButtonText: 'Tutup',
            buttonsStyling: false,
            customClass: {
                popup: 'swal-kit-popup',
                title: 'swal-kit-title',
                htmlContainer: 'swal-kit-html',
                actions: 'swal-kit-actions',
                confirmButton: 'swal-kit-btn-primary',
            },
        });
    },

    warning(message: string) {
        return toast.fire({
            icon: 'warning',
            title: message,
            timer: 5000,
        });
    },

    info(message: string) {
        return toast.fire({
            icon: 'info',
            title: message,
        });
    },

    async confirm(options: ConfirmOptions): Promise<boolean> {
        const tone = options.tone ?? 'primary';
        const result = await Swal.fire({
            icon: tone === 'danger' ? 'warning' : 'question',
            title: options.title,
            text: options.text,
            showCancelButton: true,
            confirmButtonText: options.confirmText ?? 'Lanjutkan',
            cancelButtonText: options.cancelText ?? 'Batal',
            reverseButtons: true,
            focusCancel: true,
            buttonsStyling: false,
            customClass: {
                popup: 'swal-kit-popup',
                title: 'swal-kit-title',
                htmlContainer: 'swal-kit-html',
                actions: 'swal-kit-actions',
                confirmButton: tone === 'danger' ? 'swal-kit-btn-danger' : 'swal-kit-btn-primary',
                cancelButton: 'swal-kit-btn-secondary',
            },
        });

        return Boolean(result.isConfirmed);
    },

    confirmDelete(subjectLabel: string): Promise<boolean> {
        return swal.confirm({
            title: 'Hapus data ini?',
            text: `Tindakan ini tidak dapat dibatalkan. Data "${subjectLabel}" akan dihapus permanen.`,
            confirmText: 'Ya, Hapus',
            cancelText: 'Batal',
            tone: 'danger',
        });
    },
};
