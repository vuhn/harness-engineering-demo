/** A form rule for a length in characters, counted as api counts them. */
export const characters = (label: string, min: number, max: number) => ({
  validator: (_: unknown, value = '') => {
    const length = [...value].length
    return length >= min && length <= max
      ? Promise.resolve()
      : Promise.reject(new Error(`${label} must be ${min} to ${max} characters.`))
  },
})
