import { useState } from "react";

type TextInputEvent = { currentTarget: HTMLInputElement | HTMLTextAreaElement };

// useFormFields хранит значения текстовых полей формы и ошибки от сервера;
// field(name) отдаёт свойства поля Mantine: значение, ошибку под полем и обработчик ввода.
export function useFormFields<
  Values extends Record<string, string>,
  Errors extends Partial<Record<keyof Values, string>>,
>(initial: Values) {
  const [values, setValues] = useState(initial);
  const [errors, setErrors] = useState<Errors>({} as Errors);

  function field(name: keyof Values) {
    return {
      value: values[name],
      error: errors[name],
      onChange: (event: TextInputEvent) => {
        const { value } = event.currentTarget;
        setValues((v) => ({ ...v, [name]: value }));
      },
    };
  }

  return { values, setValues, errors, setErrors, field };
}
