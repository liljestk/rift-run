// Eagerly register all disjoint Wave 1 client feature modules without touching client.ts.
import.meta.glob("./rc_wp*.ts", { eager: true });
import "./forts";
import "./enemy_underground";
