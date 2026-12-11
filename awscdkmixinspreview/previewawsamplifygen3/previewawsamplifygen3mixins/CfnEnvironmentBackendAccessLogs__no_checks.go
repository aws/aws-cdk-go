//go:build no_runtime_type_checking

package previewawsamplifygen3mixins

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnEnvironmentBackendAccessLogs) validateToDestinationParameters(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnEnvironmentBackendAccessLogsDestProps) error {
	return nil
}

func (c *jsiiProxy_CfnEnvironmentBackendAccessLogs) validateToFirehoseParameters(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnEnvironmentBackendAccessLogsFirehoseProps) error {
	return nil
}

func (c *jsiiProxy_CfnEnvironmentBackendAccessLogs) validateToLogGroupParameters(logGroup interfacesawslogs.ILogGroupRef, props *CfnEnvironmentBackendAccessLogsLogGroupProps) error {
	return nil
}

func (c *jsiiProxy_CfnEnvironmentBackendAccessLogs) validateToS3Parameters(bucket interfacesawss3.IBucketRef, props *CfnEnvironmentBackendAccessLogsS3Props) error {
	return nil
}

