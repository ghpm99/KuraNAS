import { fireEvent, render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query';
import SettingsFactSlot from './SettingsFactSlot';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

type CountFact = { count: number };

const isCountFact = (fact: CountFact | undefined): fact is CountFact =>
	typeof fact?.count === 'number';

type SlotHarnessProps = {
	fetchFact: () => Promise<CountFact>;
	isRetryable?: boolean;
};

const SlotHarness = ({ fetchFact, isRetryable }: SlotHarnessProps) => {
	const query = useQuery({ queryKey: ['slot-fact'], queryFn: fetchFact, retry: false });
	return (
		<SettingsFactSlot
			query={query}
			isValid={isCountFact}
			fallbackErrorKey="SLOT_FALLBACK_ERROR"
			isRetryable={isRetryable}
		>
			{({ count }) => <span>{`count ${count}`}</span>}
		</SettingsFactSlot>
	);
};

const renderSlot = (props: SlotHarnessProps) =>
	render(
		<QueryClientProvider client={new QueryClient()}>
			<SlotHarness {...props} />
		</QueryClientProvider>
	);

describe('components/settings/SettingsFactSlot', () => {
	it('renders without a backend: loading first, then the fallback error', async () => {
		renderSlot({ fetchFact: () => Promise.reject(new Error('offline')) });

		expect(screen.getByLabelText('LOADING')).toBeInTheDocument();
		expect(await screen.findByText('SLOT_FALLBACK_ERROR')).toBeInTheDocument();
	});

	it('shows the server message verbatim instead of the fallback', async () => {
		renderSlot({
			fetchFact: () => Promise.reject({ response: { data: { error: 'volume offline' } } }),
		});

		expect(await screen.findByText('volume offline')).toBeInTheDocument();
		expect(screen.queryByText('SLOT_FALLBACK_ERROR')).not.toBeInTheDocument();
	});

	it('treats an invalid payload as an error', async () => {
		renderSlot({ fetchFact: () => Promise.resolve({ count: 'many' } as unknown as CountFact) });

		expect(await screen.findByText('SLOT_FALLBACK_ERROR')).toBeInTheDocument();
	});

	it('renders the fact when it is valid and offers no retry by default', async () => {
		renderSlot({ fetchFact: () => Promise.resolve({ count: 4 }) });

		expect(await screen.findByText('count 4')).toBeInTheDocument();
		expect(screen.queryByText('TRY_AGAIN')).not.toBeInTheDocument();
	});

	it('offers no retry button on error unless retryable', async () => {
		renderSlot({ fetchFact: () => Promise.reject(new Error('offline')) });

		await screen.findByText('SLOT_FALLBACK_ERROR');
		expect(screen.queryByText('TRY_AGAIN')).not.toBeInTheDocument();
	});

	it('retries the query and shows the fact once it succeeds', async () => {
		const fetchFact = jest
			.fn<Promise<CountFact>, []>()
			.mockRejectedValueOnce(new Error('offline'))
			.mockResolvedValue({ count: 9 });
		renderSlot({ fetchFact, isRetryable: true });

		fireEvent.click(await screen.findByText('TRY_AGAIN'));

		expect(await screen.findByText('count 9')).toBeInTheDocument();
		expect(fetchFact).toHaveBeenCalledTimes(2);
	});
});
