import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import AnalyticsToolbar from './AnalyticsToolbar';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string, params?: { time?: string }) =>
            params?.time === undefined ? key : `${key}|${params.time}`,
    }),
}));

const MINUTE_IN_MS = 60_000;

const fetchActiveBlock = jest.fn();
const fetchInactiveBlock = jest.fn();

const ActiveBlock = ({ blockName = 'active-block' }: { blockName?: string }) => {
    useQuery({
        queryKey: ['analytics', blockName],
        queryFn: async () => fetchActiveBlock(),
        staleTime: Infinity,
    });
    return null;
};

const renderToolbarWithBlocks = (
    queryClient: QueryClient,
    isBlockMounted = true,
    extraBlockName?: string
) =>
    render(
        <QueryClientProvider client={queryClient}>
            <MemoryRouter>
                <AnalyticsToolbar />
                {isBlockMounted ? <ActiveBlock /> : null}
                {extraBlockName ? <ActiveBlock blockName={extraBlockName} /> : null}
            </MemoryRouter>
        </QueryClientProvider>
    );

describe('AnalyticsToolbar freshness and refresh', () => {
    beforeEach(() => {
        fetchActiveBlock.mockReset().mockResolvedValue('active');
        fetchInactiveBlock.mockReset().mockResolvedValue('inactive');
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('hides the updated label while no block has data', () => {
        renderToolbarWithBlocks(new QueryClient(), false);

        expect(screen.queryByText(/ANALYTICS_UPDATED_AGO/)).not.toBeInTheDocument();
    });

    it('refetches only mounted blocks and leaves inactive ones stale', async () => {
        const queryClient = new QueryClient();
        await queryClient.fetchQuery({
            queryKey: ['analytics', 'inactive-block'],
            queryFn: async () => fetchInactiveBlock(),
            staleTime: Infinity,
        });
        renderToolbarWithBlocks(queryClient);
        await waitFor(() => expect(fetchActiveBlock).toHaveBeenCalledTimes(1));

        fireEvent.click(screen.getByRole('button', { name: 'ANALYTICS_REFRESH' }));

        await waitFor(() => expect(fetchActiveBlock).toHaveBeenCalledTimes(2));
        expect(fetchInactiveBlock).toHaveBeenCalledTimes(1);
        expect(
            queryClient.getQueryState(['analytics', 'inactive-block'])?.isInvalidated
        ).toBe(true);
    });

    it('shows a disabled busy button while refetching', async () => {
        const queryClient = new QueryClient();
        renderToolbarWithBlocks(queryClient);
        await waitFor(() => expect(fetchActiveBlock).toHaveBeenCalledTimes(1));
        await waitFor(() =>
            expect(screen.getByRole('button', { name: 'ANALYTICS_REFRESH' })).toBeEnabled()
        );

        let finishRefetch: (value: string) => void = () => undefined;
        fetchActiveBlock.mockImplementationOnce(
            () => new Promise<string>((resolve) => (finishRefetch = resolve))
        );
        fireEvent.click(screen.getByRole('button', { name: 'ANALYTICS_REFRESH' }));

        const busyButton = await screen.findByRole('button', { name: 'ANALYTICS_REFRESHING' });
        expect(busyButton).toBeDisabled();

        await act(async () => finishRefetch('done'));

        expect(await screen.findByRole('button', { name: 'ANALYTICS_REFRESH' })).toBeEnabled();
    });

    it('shows the age of the oldest active block and keeps it current with the clock', async () => {
        jest.useFakeTimers();
        const queryClient = new QueryClient();
        queryClient.setQueryData(['analytics', 'older-block'], 'older', {
            updatedAt: Date.now() - 5 * MINUTE_IN_MS,
        });
        renderToolbarWithBlocks(queryClient, true, 'older-block');
        await act(async () => {
            await jest.advanceTimersByTimeAsync(0);
        });

        expect(screen.getByText(/ANALYTICS_UPDATED_AGO\|/)).toHaveTextContent(/5/);

        await act(async () => {
            await jest.advanceTimersByTimeAsync(2 * MINUTE_IN_MS);
        });

        expect(screen.getByText(/ANALYTICS_UPDATED_AGO\|/)).toHaveTextContent(/7/);
    });
});
