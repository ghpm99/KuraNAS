import { useState } from 'react';
import { fireEvent, screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AutoShutdownLastRun from './AutoShutdownLastRun';

const lastRunCalls = (getSpy: jest.SpyInstance) =>
    getSpy.mock.calls.filter(([url]) => url === '/auto-shutdown/last-run');

const VersionedLastRun = () => {
    const [scheduleVersion, setScheduleVersion] = useState('a');
    return (
        <>
            <button onClick={() => setScheduleVersion('b')}>change</button>
            <AutoShutdownLastRun scheduleVersion={scheduleVersion} />
        </>
    );
};

const failedRun = {
    outcome: 'not_evaluated',
    occurrence_day: '2026-12-17',
    scheduled_at: '2026-12-17T00:00:00-03:00',
    is_failure: true,
    message: 'O servidor estava ligado, mas o desligamento não foi avaliado.',
};

describe('AutoShutdownLastRun', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('mounts against an absent backend and shows an isolated error with retry', async () => {
        renderWithoutBackend(<AutoShutdownLastRun scheduleVersion={null} />);

        expect(await screen.findByRole('alert')).toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });

    it('shows the occurrence date time and the backend message for a success', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({
            data: {
                outcome: 'shut_down',
                occurrence_day: '2026-12-17',
                scheduled_at: '2026-12-17T00:00:00-03:00',
                is_failure: false,
                message: 'O servidor foi desligado.',
            },
        });

        renderWithoutBackend(<AutoShutdownLastRun scheduleVersion={null} />);

        const line = await screen.findByTestId('auto-shutdown-last-run');
        expect(line).toHaveTextContent('O servidor foi desligado.');
        expect(line).toHaveTextContent(/2026|26/);
        expect(line.className).not.toMatch(/lastRunFailure/);
    });

    it('highlights a failure with the error style', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({ data: failedRun });

        renderWithoutBackend(<AutoShutdownLastRun scheduleVersion={null} />);

        const line = await screen.findByTestId('auto-shutdown-last-run');
        expect(line).toHaveTextContent(failedRun.message);
        expect(line.className).toMatch(/lastRunFailure/);
    });

    it('shows only the message when there is no concluded run', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({
            data: {
                outcome: 'none',
                occurrence_day: null,
                scheduled_at: null,
                is_failure: false,
                message: 'Ainda não houve execução do desligamento automático.',
            },
        });

        renderWithoutBackend(<AutoShutdownLastRun scheduleVersion={null} />);

        const line = await screen.findByTestId('auto-shutdown-last-run');
        expect(line).toHaveTextContent('Ainda não houve execução do desligamento automático.');
        expect(line).not.toHaveTextContent('—');
        expect(line.className).not.toMatch(/lastRunFailure/);
    });

    it('treats a malformed payload as a load error', async () => {
        jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        renderWithoutBackend(<AutoShutdownLastRun scheduleVersion={null} />);

        expect(await screen.findByRole('alert')).toBeInTheDocument();
        expect(screen.queryByTestId('auto-shutdown-last-run')).not.toBeInTheDocument();
    });

    it('retries the load from the error alert and then shows the run', async () => {
        const getSpy = jest
            .spyOn(apiBase, 'get')
            .mockRejectedValueOnce(new Error('offline'))
            .mockResolvedValue({ data: failedRun });

        renderWithoutBackend(<AutoShutdownLastRun scheduleVersion={null} />);
        fireEvent.click(await screen.findByRole('button'));

        await waitFor(() =>
            expect(screen.getByTestId('auto-shutdown-last-run')).toBeInTheDocument()
        );
        expect(lastRunCalls(getSpy)).toHaveLength(2);
    });

    it('refetches when the schedule version changes', async () => {
        const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({ data: failedRun });
        renderWithoutBackend(<VersionedLastRun />);
        await screen.findByTestId('auto-shutdown-last-run');

        fireEvent.click(screen.getByText('change'));

        await waitFor(() => expect(lastRunCalls(getSpy)).toHaveLength(2));
    });
});
