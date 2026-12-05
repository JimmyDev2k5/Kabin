import * as Select from '@radix-ui/react-select';
import { Icon } from './Icon';

interface ChoiceSelectProps {
  label: string;
  value: string;
  options: { value: string; label: string; language?: string; detail?: string }[];
  onChange: (value: string) => void;
  placeholder?: string;
  compactLabel?: string;
  sidebar?: boolean;
}

export function ChoiceSelect({ label, value, options, onChange, placeholder, compactLabel, sidebar }: ChoiceSelectProps) {
  return (
    <Select.Root value={value} onValueChange={onChange}>
      <Select.Trigger className="choice-trigger" aria-label={label}>
        <Select.Value placeholder={placeholder}>{compactLabel}</Select.Value>
        <Select.Icon asChild><Icon name="chevron" /></Select.Icon>
      </Select.Trigger>
      <Select.Portal>
        <Select.Content className="choice-menu menu-surface" position="popper" side={sidebar ? 'top' : 'bottom'}
          align={sidebar ? 'end' : 'start'} sideOffset={6} collisionPadding={10} aria-label={label}
          onEscapeKeyDown={(event) => event.stopPropagation()}>
          <Select.ScrollUpButton className="choice-scroll"><Icon name="chevron" /></Select.ScrollUpButton>
          <Select.Viewport>
            {options.map((option) => (
              <Select.Item key={option.value} value={option.value} className="choice-item menu-row" textValue={option.label}>
                <div className="choice-item-copy">
                  <Select.ItemText><span lang={option.language}>{option.label}</span></Select.ItemText>
                  {option.detail && <small>{option.detail}</small>}
                </div>
                <Select.ItemIndicator className="choice-indicator"><Icon name="check" /></Select.ItemIndicator>
              </Select.Item>
            ))}
          </Select.Viewport>
          <Select.ScrollDownButton className="choice-scroll"><Icon name="chevron" /></Select.ScrollDownButton>
        </Select.Content>
      </Select.Portal>
    </Select.Root>
  );
}
