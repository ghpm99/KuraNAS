import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import SystemMonitorSettingsSection from './SystemMonitorSettingsSection';

it('renders without a mocked backend', () => {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <SnackbarProvider>
                <SystemMonitorSettingsSection />
            </SnackbarProvider>
        </QueryClientProvider>
    );

    expect(screen.getByText('SETTINGS_SYSTEM_MONITOR_TITLE')).toBeInTheDocument();
});
