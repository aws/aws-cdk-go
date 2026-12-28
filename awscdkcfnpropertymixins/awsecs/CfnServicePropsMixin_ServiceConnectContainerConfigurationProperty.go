package awsecs


// Contains a configuration setting for the Service Connect proxy container, such as the log level.
//
// Specify exactly one member in each object.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   serviceConnectContainerConfigurationProperty := &ServiceConnectContainerConfigurationProperty{
//   	LogLevel: jsii.String("logLevel"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-serviceconnectcontainerconfiguration.html
//
type CfnServicePropsMixin_ServiceConnectContainerConfigurationProperty struct {
	// The log level of the Service Connect proxy container.
	//
	// Set the log level to ``debug`` to collect more detailed proxy logs when you troubleshoot connectivity issues between services, and set it back to ``info`` when you finish. Debug logging increases the volume of logs that the proxy container writes. If you don't specify a log level, the default is ``info``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-service-serviceconnectcontainerconfiguration.html#cfn-ecs-service-serviceconnectcontainerconfiguration-loglevel
	//
	LogLevel *string `field:"optional" json:"logLevel" yaml:"logLevel"`
}

