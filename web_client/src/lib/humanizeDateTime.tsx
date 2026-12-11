import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import "dayjs/locale/en"; // or import other locales as needed
import { useTranslation } from "react-i18next";

dayjs.extend(relativeTime);

export function useHumanizeDateTime({ datetimeStr }: { datetimeStr: string }) {
  const { i18n } = useTranslation();
  // Set the locale on this instance only: changing dayjs's global locale on
  // every render of every card is work, and a side effect of rendering.
  // (Called with no name, locale() reads the locale instead of setting it.)
  const date = dayjs(datetimeStr);
  return (i18n.language ? date.locale(i18n.language) : date).fromNow();
}
