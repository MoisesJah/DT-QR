import { IsNotEmptyObject } from 'class-validator';

export class StatisticsRequestDto {
  @IsNotEmptyObject()
  matrices: Record<string, number[][]>;
}
