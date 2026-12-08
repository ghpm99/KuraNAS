import Button from '@mui/material/Button';
import { useState } from 'react';
import styles from './EmailSettingsSection.module.css';

type EmailLinkGuideProps = {
	title: string;
	steps: string[];
};

const EmailLinkGuide = ({ title, steps }: EmailLinkGuideProps) => {
	const [isOpen, setIsOpen] = useState(false);

	return (
		<div className={styles.guide}>
			<Button
				variant="text"
				size="small"
				aria-expanded={isOpen}
				onClick={() => setIsOpen((wasOpen) => !wasOpen)}
			>
				{title}
			</Button>
			{isOpen ? (
				<ol className={styles.guideSteps}>
					{steps.map((step) => (
						<li key={step}>{step}</li>
					))}
				</ol>
			) : null}
		</div>
	);
};

export default EmailLinkGuide;
