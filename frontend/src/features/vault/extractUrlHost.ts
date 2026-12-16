const schemePrefix = /^[a-z][a-z0-9+.-]*:\/\//i;

export const extractUrlHost = (address: string | undefined): string => {
    const trimmedAddress = address?.trim() ?? '';
    if (trimmedAddress === '') return '';
    try {
        const parsedUrl = new URL(
            schemePrefix.test(trimmedAddress) ? trimmedAddress : `https://${trimmedAddress}`
        );
        return parsedUrl.hostname.replace(/^www\./, '');
    } catch {
        return trimmedAddress.replace(schemePrefix, '');
    }
};
