export type ErrorObject = {
	[key: string]: string | ErrorObject;
};
export type ValidatedForm = {
	schema?: any;
	fields: any;
	errors: ErrorObject;
	isSubmitting: boolean;
};

export type SelectOption = {
	value: string | number;
	display: string;
	enabled?: boolean;
	tooltip?: string;
	childs?: SelectOptions;
};

export type SelectOptions = SelectOption[];
