/**
 * The React Native twin of examples/native-todo (Tern Native): the same
 * three screens, the same data and the same behaviour, written the way a
 * React Native developer would write it (FlatList with keyExtractor,
 * getItemLayout and memoized rows; the community packages for the
 * controls core React Native no longer ships).
 *
 * Props come from the native side (launch arguments, see AppDelegate and
 * MainActivity): todos, rows, tab, remote. Without them the app starts as
 * native-todo does with its tern.json.
 */
import React, { memo, useCallback, useMemo, useRef, useState } from 'react';
import {
  FlatList,
  ListRenderItem,
  Platform,
  Pressable,
  ScrollView,
  StatusBar,
  StyleSheet,
  Switch,
  Text,
  TextInput,
  View,
  useColorScheme,
} from 'react-native';
import { SafeAreaProvider, SafeAreaView } from 'react-native-safe-area-context';
import { MenuView } from '@react-native-menu/menu';
import Slider from '@react-native-community/slider';
import DateTimePicker, { DateTimePickerAndroid } from '@react-native-community/datetimepicker';

type Todo = { id: number; title: string; done: boolean };
type Row = { id: number; title: string; done: boolean };
type Tab = 'todos' | 'rows' | 'form';
type Props = { todos?: Todo[]; rows?: number; tab?: Tab; remote?: string };

const DEFAULT_TODOS: Todo[] = [
  { id: 1, title: 'Release v1.30 schreiben', done: true },
  { id: 2, title: 'Tern Native: Phase 1', done: false },
  { id: 3, title: 'Simulator-Screenshots', done: false },
];

const FILTERS = [
  { id: 'all', label: 'Alle' },
  { id: 'open', label: 'Offen' },
  { id: 'done', label: 'Erledigt' },
] as const;
type Filter = (typeof FILTERS)[number]['id'];

// The rows have one line of text, so they have a fixed height: the 43 points
// Tern Native's layout gives them (10 + the line + 10 + the 1-point border).
const ROW_HEIGHT = 43;

export default function App(props: Props) {
  const dark = useColorScheme() === 'dark';
  const s = dark ? darkStyles : lightStyles;
  return (
    <SafeAreaProvider>
      <StatusBar barStyle={dark ? 'light-content' : 'dark-content'} />
      <SafeAreaView style={s.app} edges={['top', 'bottom', 'left', 'right']}>
        <TodoApp {...props} s={s} dark={dark} />
      </SafeAreaView>
    </SafeAreaProvider>
  );
}

function TodoApp({
  todos: initial = DEFAULT_TODOS,
  rows: rowCount = 1000,
  tab: startTab = 'todos',
  remote = '',
  s,
  dark,
}: Props & { s: Styles; dark: boolean }) {
  const [tab, setTab] = useState<Tab>(startTab);

  // Todos.
  const [todos, setTodos] = useState<Todo[]>(() => initial.map((t) => ({ ...t })));
  const [draft, setDraft] = useState('');
  const [filter, setFilter] = useState<Filter>('all');
  const nextId = useRef(initial.length + 1);
  const [status, setStatus] = useState('');

  const left = useMemo(() => todos.filter((t) => !t.done).length, [todos]);
  const shown = useMemo(
    () => (filter === 'all' ? todos : todos.filter((t) => (filter === 'done' ? t.done : !t.done))),
    [todos, filter],
  );

  const add = useCallback(() => {
    const title = draft.trim();
    if (!title) return;
    setTodos((ts) => [...ts, { id: nextId.current++, title, done: false }]);
    setDraft('');
  }, [draft]);
  const toggleTodo = useCallback((id: number) => {
    setTodos((ts) => ts.map((t) => (t.id === id ? { ...t, done: !t.done } : t)));
  }, []);
  const removeTodo = useCallback((id: number) => {
    setTodos((ts) => ts.filter((t) => t.id !== id));
  }, []);

  const load = useCallback(async () => {
    setStatus('Lädt …');
    try {
      const res = await fetch(remote);
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const list: { title: string; done?: boolean }[] = await res.json();
      setTodos((ts) => [...ts, ...list.map((t) => ({ id: nextId.current++, title: t.title, done: !!t.done }))]);
      setStatus(`${list.length} geladen`);
      setTimeout(() => setStatus(''), 1000);
    } catch (e: any) {
      setStatus(`Fehler: ${e.message}`);
    }
  }, [remote]);

  // The long list.
  const [rows, setRows] = useState<Row[]>(() =>
    Array.from({ length: rowCount }, (_, i) => ({ id: i + 1, title: `Zeile ${i + 1}`, done: i % 7 === 0 })),
  );
  const [note, setNote] = useState('');
  const ticked = useMemo(() => rows.filter((r) => r.done).length, [rows]);
  const toggleRow = useCallback((id: number) => {
    setRows((rs) => rs.map((r) => (r.id === id ? { ...r, done: !r.done } : r)));
  }, []);

  // The form.
  const [prio, setPrio] = useState('mittel');
  const [text, setText] = useState('');
  const [level, setLevel] = useState(40);
  const [alerts, setAlerts] = useState(true);
  const [done, setDone] = useState(false);
  const [due, setDue] = useState('2026-12-24');

  const title = tab === 'todos' ? 'Todos' : tab === 'rows' ? 'Liste' : 'Formular';
  const ph = dark ? '#636366' : '#9ca3af';

  return (
    <>
      <View style={s.header}>
        <Text style={s.h1}>{title}</Text>
        <View style={s.tabs}>
          <TabButton s={s} label="Todos" active={tab === 'todos'} onPress={() => setTab('todos')} />
          <TabButton s={s} label={`${rows.length} Zeilen`} active={tab === 'rows'} onPress={() => setTab('rows')} />
          <TabButton s={s} label="Formular" active={tab === 'form'} onPress={() => setTab('form')} />
        </View>
      </View>

      {tab === 'todos' ? (
        <TodosScreen
          s={s}
          ph={ph}
          shown={shown}
          left={left}
          total={todos.length}
          status={status}
          draft={draft}
          setDraft={setDraft}
          add={add}
          filter={filter}
          setFilter={setFilter}
          remote={remote}
          load={load}
          toggle={toggleTodo}
          remove={removeTodo}
        />
      ) : tab === 'form' ? (
        <ScrollView style={s.scroll} contentContainerStyle={s.scrollContent}>
          <Text style={s.label}>Priorität</Text>
          <MenuView
            style={s.selectWrap}
            onPressAction={({ nativeEvent }) => setPrio(nativeEvent.event)}
            actions={[
              { id: 'hoch', title: 'Hoch', state: prio === 'hoch' ? 'on' : 'off' },
              { id: 'mittel', title: 'Mittel', state: prio === 'mittel' ? 'on' : 'off' },
              { id: 'niedrig', title: 'Niedrig', state: prio === 'niedrig' ? 'on' : 'off' },
            ]}
          >
            <View style={s.select}>
              <Text style={s.selectText}>{prio === 'hoch' ? 'Hoch' : prio === 'mittel' ? 'Mittel' : 'Niedrig'}</Text>
              <Text style={s.chevron}>⌃⌄</Text>
            </View>
          </MenuView>
          <Text style={s.label}>Notiz</Text>
          <TextInput
            style={[s.textarea, s.labelGap]}
            placeholder="Mehrere Zeilen …"
            placeholderTextColor={ph}
            multiline
            value={text}
            onChangeText={setText}
          />
          <Text style={s.label}>Lautstärke {level}</Text>
          <Slider
            style={[s.slider, s.labelGap]}
            minimumValue={0}
            maximumValue={100}
            step={5}
            value={level}
            onValueChange={setLevel}
          />
          <View style={s.line}>
            <Text style={s.lineLabel}>Erinnerungen</Text>
            <Switch value={alerts} onValueChange={setAlerts} />
          </View>
          <View style={s.line}>
            <Text style={s.lineLabel}>Erledigt</Text>
            <Pressable accessibilityRole="checkbox" accessibilityState={{ checked: done }} onPress={() => setDone((d) => !d)}>
              <View style={[s.box, done && s.boxOn]}>{done ? <Text style={s.boxMark}>✓</Text> : null}</View>
            </Pressable>
          </View>
          <View style={s.line}>
            <Text style={s.lineLabel}>Fällig</Text>
            <DateField s={s} value={due} onChange={setDue} />
          </View>
          <Text style={s.sub}>
            {prio} · {text.split('\n').length} Zeilen · {level} · {alerts ? 'an' : 'aus'} · {done ? 'erledigt' : 'offen'} · {due}
          </Text>
        </ScrollView>
      ) : (
        <RowsScreen s={s} ph={ph} rows={rows} toggle={toggleRow} note={note} setNote={setNote} ticked={ticked} />
      )}
    </>
  );
}

function TabButton({ s, label, active, onPress }: { s: Styles; label: string; active: boolean; onPress: () => void }) {
  return (
    <Pressable style={[s.tab, active && s.tabActive]} onPress={onPress} accessibilityRole="tab">
      <Text style={[s.tabText, active && s.tabTextActive]}>{label}</Text>
    </Pressable>
  );
}

type TodosProps = {
  s: Styles;
  ph: string;
  shown: Todo[];
  left: number;
  total: number;
  status: string;
  draft: string;
  setDraft: (t: string) => void;
  add: () => void;
  filter: Filter;
  setFilter: (f: Filter) => void;
  remote: string;
  load: () => void;
  toggle: (id: number) => void;
  remove: (id: number) => void;
};

function TodosScreen(p: TodosProps) {
  const { s, toggle, remove } = p;
  const renderItem = useCallback<ListRenderItem<Todo>>(
    ({ item }) => <TodoItem s={s} todo={item} toggle={toggle} remove={remove} />,
    [s, toggle, remove],
  );
  const header = (
    <>
      <Text style={s.sub}>
        {p.left} offen · {p.total} insgesamt{p.status ? ` · ${p.status}` : ''}
      </Text>
      <View style={s.newRow}>
        <TextInput
          style={s.field}
          placeholder="Was ist zu tun?"
          placeholderTextColor={p.ph}
          value={p.draft}
          onChangeText={p.setDraft}
          onSubmitEditing={p.add}
          submitBehavior="submit"
          returnKeyType="done"
        />
        <Pressable style={s.add} onPress={p.add}>
          <Text style={s.addText}>Hinzufügen</Text>
        </Pressable>
      </View>
      <View style={s.filters}>
        {FILTERS.map((f) => (
          <Pressable key={f.id} style={[s.filter, p.filter === f.id && s.filterActive]} onPress={() => p.setFilter(f.id)}>
            <Text style={[s.filterText, p.filter === f.id && s.filterTextActive]}>{f.label}</Text>
          </Pressable>
        ))}
        {p.remote ? (
          <Pressable style={s.filter} onPress={p.load}>
            <Text style={s.filterText}>Laden</Text>
          </Pressable>
        ) : null}
      </View>
    </>
  );
  return (
    <FlatList
      style={s.scroll}
      contentContainerStyle={s.scrollContent}
      data={p.shown}
      keyExtractor={todoKey}
      renderItem={renderItem}
      ListHeaderComponent={header}
      ListEmptyComponent={
        <View style={[s.li, s.empty]}>
          <Text style={s.emptyText}>Nichts zu tun.</Text>
        </View>
      }
      keyboardShouldPersistTaps="handled"
    />
  );
}

const todoKey = (t: Todo) => String(t.id);

const TodoItem = memo(function TodoItem({
  s,
  todo,
  toggle,
  remove,
}: {
  s: Styles;
  todo: Todo;
  toggle: (id: number) => void;
  remove: (id: number) => void;
}) {
  return (
    <View style={s.li}>
      <Pressable
        style={[s.check, todo.done && s.checkDone]}
        onPress={() => toggle(todo.id)}
        accessibilityRole="checkbox"
        accessibilityState={{ checked: todo.done }}
      >
        <Text style={s.checkMark}>{todo.done ? '✓' : ''}</Text>
      </Pressable>
      <Text style={[s.title, todo.done && s.titleDone]}>{todo.title}</Text>
      <Pressable style={s.del} onPress={() => remove(todo.id)} accessibilityRole="button">
        <Text style={s.delText}>×</Text>
      </Pressable>
    </View>
  );
});

type RowsProps = {
  s: Styles;
  ph: string;
  rows: Row[];
  toggle: (id: number) => void;
  note: string;
  setNote: (t: string) => void;
  ticked: number;
};

function RowsScreen({ s, ph, rows, toggle, note, setNote, ticked }: RowsProps) {
  const renderItem = useCallback<ListRenderItem<Row>>(({ item }) => <RowItem s={s} row={item} toggle={toggle} />, [s, toggle]);
  return (
    <>
      <View style={s.bar}>
        <TextInput style={s.field} placeholder="Notiz" placeholderTextColor={ph} value={note} onChangeText={setNote} />
        <Text style={s.count}>
          {note.length} Zeichen · {ticked} ✓
        </Text>
      </View>
      <FlatList
        style={s.scroll}
        data={rows}
        keyExtractor={rowKey}
        renderItem={renderItem}
        getItemLayout={rowLayout}
        keyboardShouldPersistTaps="handled"
      />
    </>
  );
}

const rowKey = (r: Row) => String(r.id);
const rowLayout = (_: ArrayLike<Row> | null | undefined, index: number) => ({
  length: ROW_HEIGHT,
  offset: ROW_HEIGHT * index,
  index,
});

const RowItem = memo(function RowItem({ s, row, toggle }: { s: Styles; row: Row; toggle: (id: number) => void }) {
  return (
    <View style={s.row}>
      <Pressable
        onPress={() => toggle(row.id)}
        hitSlop={8}
        accessibilityRole="checkbox"
        accessibilityState={{ checked: row.done }}
      >
        <View style={[s.box, row.done && s.boxOn]}>{row.done ? <Text style={s.boxMark}>✓</Text> : null}</View>
      </Pressable>
      <Text style={[s.name, row.done && s.nameTicked]}>{row.title}</Text>
      <Text style={s.num}>#{row.id}</Text>
    </View>
  );
});

function DateField({ s, value, onChange }: { s: Styles; value: string; onChange: (v: string) => void }) {
  const date = new Date(`${value}T12:00:00`);
  const set = (d?: Date) => {
    if (!d) return;
    const pad = (n: number) => String(n).padStart(2, '0');
    onChange(`${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`);
  };
  if (Platform.OS === 'ios') {
    return <DateTimePicker value={date} mode="date" display="compact" onChange={(_, d) => set(d)} />;
  }
  return (
    <Pressable
      style={s.datePill}
      onPress={() => DateTimePickerAndroid.open({ value: date, mode: 'date', onChange: (_, d) => set(d) })}
    >
      <Text style={s.dateText}>{date.toLocaleDateString()}</Text>
    </Pressable>
  );
}

function makeStyles(dark: boolean) {
  const c = dark
    ? {
        bg: '#000000',
        fg: '#f2f3f5',
        line: '#2c2c2e',
        tab: '#8b87ff',
        tabOn: '#5e5ce6',
        fieldBg: '#1c1c1e',
        fieldBorder: '#3a3a3c',
        add: '#5e5ce6',
        chip: '#2c2c2e',
        chipFg: '#d1d5db',
        chipOn: '#f2f3f5',
        chipOnFg: '#000000',
        card: '#1c1c1e',
        checkBorder: '#636366',
        checkBg: '#1c1c1e',
        doneGreen: '#30d158',
        rowLine: '#2c2c2e',
        muted: '#8e8e93',
        faint: '#636366',
        accent: '#0a84ff',
        boxBorder: '#636366',
      }
    : {
        bg: '#f4f5f7',
        fg: '#1d2330',
        line: '#e5e7eb',
        tab: '#4f46e5',
        tabOn: '#4f46e5',
        fieldBg: '#ffffff',
        fieldBorder: '#d0d5dd',
        add: '#4f46e5',
        chip: '#e5e7eb',
        chipFg: '#374151',
        chipOn: '#1d2330',
        chipOnFg: '#ffffff',
        card: '#ffffff',
        checkBorder: '#9ca3af',
        checkBg: '#ffffff',
        doneGreen: '#16a34a',
        rowLine: '#eef0f3',
        muted: '#6b7280',
        faint: '#9ca3af',
        accent: '#007aff',
        boxBorder: '#8e8e93',
      };
  return StyleSheet.create({
    app: { flex: 1, backgroundColor: c.bg },
    header: { paddingTop: 8, paddingHorizontal: 20 },
    h1: { fontSize: 32, fontWeight: '700', marginVertical: 8, color: c.fg },
    tabs: { flexDirection: 'row', gap: 6, paddingBottom: 12, borderBottomWidth: 1, borderBottomColor: c.line },
    tab: { paddingVertical: 6, paddingHorizontal: 12, borderRadius: 8 },
    tabActive: { backgroundColor: c.tabOn },
    tabText: { fontSize: 15, fontWeight: '600', color: c.tab },
    tabTextActive: { color: '#ffffff' },
    scroll: { flex: 1 },
    scrollContent: { paddingTop: 12, paddingHorizontal: 20, paddingBottom: 32 },
    sub: { marginBottom: 16, color: c.muted, fontSize: 14 },
    newRow: { flexDirection: 'row', gap: 8, marginBottom: 12 },
    field: {
      flex: 1,
      paddingVertical: 10,
      paddingHorizontal: 12,
      fontSize: 16,
      color: c.fg,
      backgroundColor: c.fieldBg,
      borderWidth: 1,
      borderColor: c.fieldBorder,
      borderRadius: 10,
    },
    add: { paddingVertical: 10, paddingHorizontal: 14, borderRadius: 10, backgroundColor: c.add, justifyContent: 'center' },
    addText: { color: '#ffffff', fontWeight: '700', fontSize: 16 },
    filters: { flexDirection: 'row', gap: 6, marginBottom: 12 },
    filter: { paddingVertical: 6, paddingHorizontal: 12, borderRadius: 999, backgroundColor: c.chip },
    filterActive: { backgroundColor: c.chipOn },
    filterText: { color: c.chipFg, fontSize: 14 },
    filterTextActive: { color: c.chipOnFg },
    li: {
      flexDirection: 'row',
      alignItems: 'center',
      gap: 12,
      padding: 12,
      marginBottom: 8,
      backgroundColor: c.card,
      borderRadius: 12,
    },
    check: {
      width: 26,
      height: 26,
      borderRadius: 13,
      borderWidth: 2,
      borderColor: c.checkBorder,
      backgroundColor: c.checkBg,
      alignItems: 'center',
      justifyContent: 'center',
    },
    checkDone: { backgroundColor: c.doneGreen, borderColor: c.doneGreen },
    checkMark: { color: '#ffffff', fontSize: 14, fontWeight: '700' },
    title: { flex: 1, fontSize: 16, color: c.fg },
    titleDone: { color: c.faint, textDecorationLine: 'line-through' },
    del: { paddingHorizontal: 6 },
    delText: { color: c.faint, fontSize: 22 },
    empty: { justifyContent: 'center' },
    emptyText: { color: c.muted, fontSize: 16 },
    bar: {
      flexDirection: 'row',
      alignItems: 'center',
      gap: 10,
      paddingVertical: 12,
      paddingHorizontal: 20,
      borderBottomWidth: 1,
      borderBottomColor: c.line,
    },
    count: { color: c.muted, fontSize: 13 },
    row: {
      height: ROW_HEIGHT,
      flexDirection: 'row',
      alignItems: 'center',
      gap: 12,
      paddingHorizontal: 20,
      backgroundColor: c.card,
      borderBottomWidth: 1,
      borderBottomColor: c.rowLine,
    },
    box: {
      width: 20,
      height: 20,
      borderRadius: 4,
      borderWidth: 1.5,
      borderColor: c.boxBorder,
      alignItems: 'center',
      justifyContent: 'center',
    },
    boxOn: { backgroundColor: c.accent, borderColor: c.accent },
    boxMark: { color: '#ffffff', fontSize: 13, fontWeight: '700' },
    name: { flex: 1, fontSize: 16, color: c.fg },
    nameTicked: { color: c.muted },
    num: { color: c.faint, fontSize: 13 },
    label: { fontSize: 15, fontWeight: '600', color: c.fg, marginBottom: 6 },
    labelGap: { marginBottom: 16 },
    selectWrap: { alignSelf: 'flex-start', marginBottom: 16 },
    select: {
      flexDirection: 'row',
      alignItems: 'center',
      paddingVertical: 8,
      paddingLeft: 10,
      paddingRight: 10,
      gap: 14,
      backgroundColor: c.fieldBg,
      borderWidth: 1,
      borderColor: c.fieldBorder,
      borderRadius: 10,
    },
    selectText: { fontSize: 16, color: c.fg },
    chevron: { fontSize: 10, color: c.muted },
    textarea: {
      minHeight: 64,
      paddingVertical: 8,
      paddingHorizontal: 10,
      fontSize: 16,
      color: c.fg,
      backgroundColor: c.fieldBg,
      borderWidth: 1,
      borderColor: c.fieldBorder,
      borderRadius: 10,
      textAlignVertical: 'top',
    },
    slider: { width: '100%', height: 32 },
    line: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 },
    lineLabel: { fontSize: 15, fontWeight: '600', color: c.fg },
    datePill: { paddingVertical: 6, paddingHorizontal: 12, borderRadius: 999, backgroundColor: c.chip },
    dateText: { fontSize: 16, color: c.fg },
  });
}

type Styles = ReturnType<typeof makeStyles>;
const lightStyles = makeStyles(false);
const darkStyles = makeStyles(true);
