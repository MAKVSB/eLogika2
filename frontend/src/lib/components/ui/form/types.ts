export type ErrorObject = {
	[key: string]: string | ErrorObject;
};
export type ValidatedForm = {
	schema?: any;
	fields: any;
	errors: ErrorObject;
	isSubmitting: boolean;
};

export type SelectValue = {
	value: string | undefined;
	display: string | undefined;
};

export type SelectOption = {
	value: string;
	display: string;
	enabled?: boolean;
	tooltip?: string;
	childs?: SelectOptions;
};

export type SelectOptions = SelectOption[];
