import { fireEvent, screen } from '@testing-library/react';
import AnalyticsErrorState from './AnalyticsErrorState';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsErrorState without a backend', () => {
    it('renders only the message when there is nothing to retry', () => {
        renderWithoutBackend(<AnalyticsErrorState messageKey="ANALYTICS_ERROR_LOAD_BLOCK" />);

        expect(screen.getByText('ANALYTICS_ERROR_LOAD_BLOCK')).toBeInTheDocument();
        expect(screen.queryByRole('button')).not.toBeInTheDocument();
    });

    it('renders the retry action and calls it without a backend message', () => {
        const onRetry = jest.fn();
        renderWithoutBackend(
            <AnalyticsErrorState messageKey="ANALYTICS_ERROR_LOAD_BLOCK" onRetry={onRetry} />
        );

        fireEvent.click(screen.getByRole('button'));

        expect(screen.getByText('ANALYTICS_ERROR_LOAD_BLOCK')).toBeInTheDocument();
        expect(onRetry).toHaveBeenCalledTimes(1);
    });

    it('shows the backend message verbatim next to the retry action', () => {
        renderWithoutBackend(
            <AnalyticsErrorState
                messageKey="ANALYTICS_ERROR_LOAD_BLOCK"
                backendMessage="disk offline"
                onRetry={() => undefined}
            />
        );

        expect(screen.getByText('disk offline')).toBeInTheDocument();
    });
});
