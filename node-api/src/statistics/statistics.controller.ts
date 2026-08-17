import { Body, Controller, HttpCode, HttpStatus, Post, UseGuards } from '@nestjs/common';
import { JwtAuthGuard } from '../common/guards/jwt-auth.guard';
import { StatisticsRequestDto } from './dto/statistics-request.dto';
import { StatisticsResult, StatisticsService } from './statistics.service';

@Controller('api/v1/statistics')
@UseGuards(JwtAuthGuard)
export class StatisticsController {
  constructor(private readonly statisticsService: StatisticsService) {}

  @Post()
  @HttpCode(HttpStatus.OK)
  compute(@Body() body: StatisticsRequestDto): StatisticsResult {
    return this.statisticsService.compute(body.matrices);
  }
}
