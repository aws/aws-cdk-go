//go:build no_runtime_type_checking

package previewawslogsmixins

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) validateToDestinationParameters(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnLogGroupInsightsQueryLogsDestProps) error {
	return nil
}

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) validateToFirehoseParameters(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnLogGroupInsightsQueryLogsFirehoseProps) error {
	return nil
}

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) validateToLogGroupParameters(logGroup interfacesawslogs.ILogGroupRef, props *CfnLogGroupInsightsQueryLogsLogGroupProps) error {
	return nil
}

func (c *jsiiProxy_CfnLogGroupInsightsQueryLogs) validateToS3Parameters(bucket interfacesawss3.IBucketRef, props *CfnLogGroupInsightsQueryLogsS3Props) error {
	return nil
}

