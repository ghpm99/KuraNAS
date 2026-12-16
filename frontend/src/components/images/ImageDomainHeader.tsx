import useI18n from '@/components/i18n/provider/i18nContext';
import PageHeader from '@/components/layout/PageHeader';
import LibraryUploadActions from '@/features/files/upload/LibraryUploadActions';
import { useImageDomainHeader } from '@/components/images/useImageDomainHeader';

const ImageDomainHeader = () => {
    const { t } = useI18n();
    const { titleKey, descriptionKey } = useImageDomainHeader();

    return (
        <PageHeader
            title={t(titleKey)}
            subtitle={t(descriptionKey)}
            actions={<LibraryUploadActions category="images" />}
        />
    );
};

export default ImageDomainHeader;
