import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import UpdateSettingsSection from './UpdateSettingsSection';

describe('UpdateSettingsSection without mocks', () => {
    it('renders the update section heading and the update panel with an absent backend', () => {
        const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });

        render(
            <QueryClientProvider client={queryClient}>
                <UpdateSettingsSection />
            </QueryClientProvider>
        );

        expect(
            screen.getByRole('heading', { name: 'ABOUT_SECTION_UPDATE_TITLE' })
        ).toBeInTheDocument();
        expect(screen.getByText('ABOUT_SECTION_UPDATE_DESCRIPTION')).toBeInTheDocument();
    });
});
