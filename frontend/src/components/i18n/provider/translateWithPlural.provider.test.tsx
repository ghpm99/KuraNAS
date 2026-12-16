import { render, screen } from '@testing-library/react';
import { useQuery } from '@tanstack/react-query';
import ptBrCatalog from '../../../../../backend/translations/pt-BR.json';
import I18nProvider from './index';
import useI18n from './i18nContext';

jest.mock('@/service', () => ({ apiBase: { get: jest.fn() } }));
jest.mock('@tanstack/react-query', () => ({ useQuery: jest.fn() }));

const FolderSummary = ({ count }: { count: number }) => {
    const { t } = useI18n();
    return <span data-testid="summary">{t('IMAGES_FOLDERS_SUMMARY', { count: String(count) })}</span>;
};

describe('I18nProvider plural support', () => {
    beforeEach(() => {
        (useQuery as jest.Mock).mockReturnValue({ status: 'success', data: ptBrCatalog });
    });

    it('renders the singular for one folder', () => {
        render(
            <I18nProvider>
                <FolderSummary count={1} />
            </I18nProvider>
        );
        expect(screen.getByTestId('summary')).toHaveTextContent('1 pasta');
    });

    it('renders the plural for several folders', () => {
        render(
            <I18nProvider>
                <FolderSummary count={3} />
            </I18nProvider>
        );
        expect(screen.getByTestId('summary')).toHaveTextContent('3 pastas');
    });
});
