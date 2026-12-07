import { fireEvent, render, screen } from '@testing-library/react';
import EditAllowedIPDialog from './EditAllowedIPDialog';

const entry = { id: 7, cidr: '192.168.1.0/24', label: 'rede de casa', enabled: true, created_at: '2026-06-11' };

const renderDialog = (overrides: Partial<Parameters<typeof EditAllowedIPDialog>[0]> = {}) => {
	const props = {
		entry,
		isSaving: false,
		onCidrChange: jest.fn(),
		onCancel: jest.fn(),
		onSave: jest.fn(),
		...overrides,
	};
	render(<EditAllowedIPDialog {...props} />);
	return props;
};

describe('components/settings/EditAllowedIPDialog', () => {
	it('renders nothing open without an entry and without any provider', () => {
		render(
			<EditAllowedIPDialog entry={null} isSaving={false} onCidrChange={jest.fn()} onCancel={jest.fn()} onSave={jest.fn()} />
		);

		expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
	});

	it('opens prefilled with the entry and tolerates an entry without a name', () => {
		renderDialog({ entry: { ...entry, label: undefined } });

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_EDIT_TITLE')).toBeInTheDocument();
		const [cidrField, labelField] = screen.getAllByRole('textbox');
		expect(cidrField).toHaveValue('192.168.1.0/24');
		expect(labelField).toHaveValue('');
	});

	it('saves the edited values and reports cidr edits so the server error can clear', () => {
		const props = renderDialog();
		const [cidrField, labelField] = screen.getAllByRole('textbox');

		fireEvent.change(cidrField!, { target: { value: '10.0.0.0/8' } });
		fireEvent.change(labelField!, { target: { value: 'vpn' } });
		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_EDIT_SAVE'));

		expect(props.onCidrChange).toHaveBeenCalled();
		expect(props.onSave).toHaveBeenCalledWith('10.0.0.0/8', 'vpn');
	});

	it('shows the server error on the cidr field and blocks saving an empty cidr', () => {
		renderDialog({ cidrErrorMessage: 'IP ou faixa já cadastrado' });

		expect(screen.getByText('IP ou faixa já cadastrado')).toBeInTheDocument();
		fireEvent.change(screen.getAllByRole('textbox')[0]!, { target: { value: '   ' } });
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_EDIT_SAVE').closest('button')).toBeDisabled();
	});

	it('cancels', () => {
		const props = renderDialog();

		fireEvent.click(screen.getByText('ACTION_CANCEL'));
		expect(props.onCancel).toHaveBeenCalled();
	});
});
