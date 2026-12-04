import { fireEvent, render as rtlRender, screen, waitFor } from '@testing-library/react';
import type { ReactElement } from 'react';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter } from 'react-router-dom';
import ChatScreen from './ChatScreen';
import { apiBase } from '@/service';
import { sendChatMessage, streamChatMessage } from '@/service/assistant';

// Seam test: apiBase is mocked for the conversations list + delete; the chat
// send goes through the real streamChatMessage (fetch). The real ChatScreen +
// useAssistantChat + service/assistant.ts run, so each command asserts the exact
// endpoint/payload the backend assistant handlers decode.
jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const render = (ui: ReactElement) => rtlRender(
		<SnackbarProvider>
			<MemoryRouter>{ui}</MemoryRouter>
		</SnackbarProvider>
	);

const mockedApi = apiBase as unknown as { get: jest.Mock; post: jest.Mock; delete: jest.Mock };

describe('components/assistant/ChatScreen (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockResolvedValue({ data: [{ id: 3, title: 'Conversa' }] });
		mockedApi.delete.mockResolvedValue({ data: undefined });
		global.fetch = jest.fn().mockResolvedValue({
			ok: true,
			body: { getReader: () => ({ read: () => Promise.resolve({ done: true }) }) },
		}) as unknown as typeof fetch;
	});

	it('a failed conversations GET shows the server message and retry issues a new GET', async () => {
		mockedApi.get.mockRejectedValueOnce({
			response: { status: 500, data: { error: 'Não foi possível carregar as conversas.' } },
		});
		render(<ChatScreen />);

		expect(await screen.findByText('Não foi possível carregar as conversas.')).toBeInTheDocument();
		expect(mockedApi.get).toHaveBeenCalledTimes(1);

		fireEvent.click(screen.getByText('TRY_AGAIN'));

		await waitFor(() => expect(mockedApi.get).toHaveBeenCalledTimes(2));
		expect(await screen.findByText('Conversa')).toBeInTheDocument();
	});

	it('sending a message POSTs the message body to /assistant/chat/stream', async () => {
		render(<ChatScreen />);

		fireEvent.change(screen.getByLabelText('ASSISTANT_PLACEHOLDER'), {
			target: { value: 'Olá assistente' },
		});
		fireEvent.click(screen.getByLabelText('ASSISTANT_SEND'));

		await waitFor(() => expect(global.fetch).toHaveBeenCalledTimes(1));
		const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
		expect(String(url)).toContain('/assistant/chat/stream');
		expect(init.method).toBe('POST');
		expect(JSON.parse(init.body)).toEqual({ message: 'Olá assistente' });
	});

	it('streaming a message in a conversation with a retry POSTs conversation_id and retry_message_id', async () => {
		await streamChatMessage(
			{ conversationId: 3, message: 'Olá', retryMessageId: 11 },
			{ onDelta: jest.fn(), onDone: jest.fn(), onError: jest.fn() }
		);

		const [url, init] = (global.fetch as jest.Mock).mock.calls[0];
		expect(String(url)).toContain('/assistant/chat/stream');
		expect(JSON.parse(init.body)).toEqual({
			conversation_id: 3,
			message: 'Olá',
			retry_message_id: 11,
		});
	});

	it('sending a retry through the non-streaming endpoint POSTs the same body', async () => {
		mockedApi.post.mockResolvedValue({ data: {} });

		await sendChatMessage({ conversationId: 3, message: 'Olá', retryMessageId: 11 });

		expect(mockedApi.post).toHaveBeenCalledWith('/assistant/chat', {
			conversation_id: 3,
			message: 'Olá',
			retry_message_id: 11,
		});
	});

	it('deleting a conversation issues DELETE /assistant/conversations/:id', async () => {
		render(<ChatScreen />);
		await screen.findByText('Conversa');

		fireEvent.click(screen.getByLabelText('ASSISTANT_DELETE_CONVERSATION'));
		expect(mockedApi.delete).not.toHaveBeenCalled();
		fireEvent.click(screen.getByText('ASSISTANT_DELETE_CONFIRM_ACTION'));

		await waitFor(() =>
			expect(mockedApi.delete).toHaveBeenCalledWith('/assistant/conversations/3')
		);
		expect(await screen.findByText('ASSISTANT_DELETE_SUCCESS')).toBeInTheDocument();
	});

	it('a 404 on deleting a conversation shows the server message', async () => {
		mockedApi.delete.mockRejectedValue({
			response: { status: 404, data: { error: 'Conversa não encontrada.' } },
		});
		render(<ChatScreen />);
		await screen.findByText('Conversa');

		fireEvent.click(screen.getByLabelText('ASSISTANT_DELETE_CONVERSATION'));
		fireEvent.click(screen.getByText('ASSISTANT_DELETE_CONFIRM_ACTION'));

		expect(await screen.findByText('Conversa não encontrada.')).toBeInTheDocument();
		expect(screen.queryByText('ASSISTANT_ERROR')).not.toBeInTheDocument();
	});

	it('a 503 from the stream shows the server message and the link to the AI settings', async () => {
		global.fetch = jest.fn().mockResolvedValue({
			ok: false,
			status: 503,
			text: () => Promise.resolve(JSON.stringify({ error: 'Nenhum provedor de IA configurado' })),
		}) as unknown as typeof fetch;
		render(<ChatScreen />);

		fireEvent.change(screen.getByLabelText('ASSISTANT_PLACEHOLDER'), { target: { value: 'Olá' } });
		fireEvent.click(screen.getByLabelText('ASSISTANT_SEND'));

		expect(await screen.findByText('Nenhum provedor de IA configurado')).toBeInTheDocument();
		expect(screen.getByRole('link', { name: 'ASSISTANT_OPEN_AI_SETTINGS' })).toHaveAttribute(
			'href',
			'/settings#ai-providers'
		);
	});

	it('a failed reply after saving shows the mark and retrying POSTs conversation_id and retry_message_id', async () => {
		global.fetch = jest
			.fn()
			.mockResolvedValueOnce({
				ok: false,
				status: 503,
				text: () =>
					Promise.resolve(
						JSON.stringify({ error: 'Sem IA', conversation_id: 9, message_id: 21 })
					),
			})
			.mockResolvedValueOnce({
				ok: true,
				body: { getReader: () => ({ read: () => Promise.resolve({ done: true }) }) },
			}) as unknown as typeof fetch;
		render(<ChatScreen />);

		fireEvent.change(screen.getByLabelText('ASSISTANT_PLACEHOLDER'), { target: { value: 'Olá' } });
		fireEvent.click(screen.getByLabelText('ASSISTANT_SEND'));

		expect(await screen.findByText('ASSISTANT_MESSAGE_FAILED')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'ASSISTANT_RETRY' }));

		await waitFor(() => expect(global.fetch).toHaveBeenCalledTimes(2));
		const [, init] = (global.fetch as jest.Mock).mock.calls[1];
		expect(JSON.parse(init.body)).toEqual({ conversation_id: 9, message: '', retry_message_id: 21 });
	});
});
