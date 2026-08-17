import { Module } from '@nestjs/common';
import { ConfigModule } from '@nestjs/config';
import { StatisticsModule } from './statistics/statistics.module';

@Module({
  imports: [
    ConfigModule.forRoot({ isGlobal: true }),
    StatisticsModule,
  ],
})
export class AppModule {}
