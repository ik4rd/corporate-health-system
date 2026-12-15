import Link from "next/link";

import { DemoBanner } from "@/components/demo-banner";
import { Logo } from "@/components/logo";
import { Button } from "@/components/ui/button";

const facts = [
  "Люди, анкеты, измерения и данные устройств в системе синтетические.",
  "Оценка FINDRISC рассчитывается по ответам анкеты и профилю.",
  "Показатели носимых устройств отображаются отдельно от оценки риска.",
  "Экономические сценарии рассчитываются по заданным параметрам.",
  "Агрегированные показатели по группам меньше 10 человек не отображаются.",
];

export default function AboutDemoPage() {
  return (
    <div className="flex min-h-screen flex-col bg-canvas">
      <DemoBanner />
      <main id="main" className="mx-auto w-full max-w-2xl flex-1 px-4 py-10">
        <div className="flex items-center gap-2.5">
          <Logo className="h-8 w-8" />
          <span className="text-base font-semibold text-slate-900">
            Wellora
          </span>
        </div>

        <h1 className="mt-6 text-xl font-semibold tracking-tight text-slate-900">
          Демо-версия
        </h1>
        <p className="mt-2 text-sm leading-relaxed text-slate-600">
          Прототип платформы корпоративного здоровья для сотрудника,
          работодателя и страховщика.
        </p>

        <section className="mt-6 rounded-xl border border-slate-200 bg-white p-5">
          <h2 className="text-sm font-semibold text-slate-900">О данных</h2>
          <ul className="mt-3 space-y-2.5">
            {facts.map((item) => (
              <li
                key={item}
                className="flex gap-2.5 text-sm leading-relaxed text-slate-600"
              >
                <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-slate-300" />
                {item}
              </li>
            ))}
          </ul>
        </section>

        <section className="mt-4 rounded-xl border border-brand-200 bg-brand-50 p-5">
          <h2 className="text-sm font-semibold text-brand-900">
            Доступ к данным
          </h2>
          <p className="mt-1.5 text-sm leading-relaxed text-brand-900/80">
            Сотрудник видит только собственные данные. Работодатель видит
            агрегированные показатели по организации. Страховщик работает со
            сценариями затрат.
          </p>
        </section>

        <Link href="/login" className="mt-6 inline-block">
          <Button variant="secondary">Ко входу</Button>
        </Link>
      </main>
    </div>
  );
}
