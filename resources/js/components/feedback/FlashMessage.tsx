import { usePage } from '@inertiajs/react';
import { useEffect, useRef } from 'react';
import { swal } from '@/lib/swal';

export function FlashMessage() {
    const { flash } = usePage();
    const lastFlashRef = useRef<object | null>(null);

    useEffect(() => {
        const hasMessage =
            (typeof flash.success === 'string' && flash.success.length > 0) ||
            (typeof flash.error === 'string' && flash.error.length > 0) ||
            (typeof flash.warning === 'string' && flash.warning.length > 0) ||
            (typeof flash.info === 'string' && flash.info.length > 0);

        if (!hasMessage || lastFlashRef.current === flash) {
            return;
        }

        lastFlashRef.current = flash;

        if (typeof flash.success === 'string' && flash.success.length > 0) {
            void swal.success(flash.success);
        }
        if (typeof flash.error === 'string' && flash.error.length > 0) {
            void swal.error(flash.error);
        }
        if (typeof flash.warning === 'string' && flash.warning.length > 0) {
            void swal.warning(flash.warning);
        }
        if (typeof flash.info === 'string' && flash.info.length > 0) {
            void swal.info(flash.info);
        }
    }, [flash]);

    return null;
}
