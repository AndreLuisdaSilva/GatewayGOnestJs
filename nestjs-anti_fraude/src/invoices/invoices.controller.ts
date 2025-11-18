/* eslint-disable @typescript-eslint/no-unsafe-member-access */
/* eslint-disable @typescript-eslint/no-unsafe-call */
/* eslint-disable @typescript-eslint/no-unsafe-return */
import { Controller, Get, Param, Query } from '@nestjs/common';
import { FindAllInvoiceDto } from './dto/find-all-invoice.dto';
import { InvoicesService } from './invoices.service';

@Controller('invoices')
export class InvoicesController {
  constructor(private readonly invoicesService: InvoicesService) {}

  @Get()
  findAll(@Query() filter: FindAllInvoiceDto) {
    return this.invoicesService.findAll({
      withFraud: filter.with_fraud,
      accountId: filter.account_id,
    });
  }

  @Get(':id')
  async findOne(@Param('id') id: string) {
    try {
      return await this.invoicesService.findOne(id);
    } catch (error) {
      console.error('Error fetching invoice:', error);
      throw new Error('Failed to fetch invoice');
    }
  }
}
