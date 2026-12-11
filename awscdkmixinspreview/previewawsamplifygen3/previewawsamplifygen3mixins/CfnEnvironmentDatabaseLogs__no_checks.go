//go:build no_runtime_type_checking

package previewawsamplifygen3mixins

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) validateToDestinationParameters(destination interfacesawslogs.IDeliveryDestinationRef, props *CfnEnvironmentDatabaseLogsDestProps) error {
	return nil
}

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) validateToFirehoseParameters(deliveryStream interfacesawskinesisfirehose.IDeliveryStreamRef, props *CfnEnvironmentDatabaseLogsFirehoseProps) error {
	return nil
}

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) validateToLogGroupParameters(logGroup interfacesawslogs.ILogGroupRef, props *CfnEnvironmentDatabaseLogsLogGroupProps) error {
	return nil
}

func (c *jsiiProxy_CfnEnvironmentDatabaseLogs) validateToS3Parameters(bucket interfacesawss3.IBucketRef, props *CfnEnvironmentDatabaseLogsS3Props) error {
	return nil
}

