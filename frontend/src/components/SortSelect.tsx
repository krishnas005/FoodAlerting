import MenuItem from '@mui/material/MenuItem'
import TextField, { type TextFieldProps } from '@mui/material/TextField'
import { SORTS, type SortKey } from '../services/sort'

type Props = Pick<TextFieldProps, 'sx'> & { value: SortKey; onChange: (value: SortKey) => void }

export function SortSelect({ value, onChange, sx }: Props) {
  return (
    <TextField select label="Sort by" value={value} sx={sx}
      onChange={(event) => onChange(event.target.value as SortKey)}>
      {Object.entries(SORTS).map(([key, sort]) => <MenuItem key={key} value={key}>{sort.label}</MenuItem>)}
    </TextField>
  )
}
