package awsecs


// The configuration for a log driver volume in a daemon task definition.
//
// The volume contains the log files for each container on the container instance that uses the specified log driver in its ``logConfiguration``. Containers that use a different log driver don't write log files to the volume.
//  For the ``json-file`` log driver, the volume has one directory for each container, named with the container ID. Each directory contains the container's log file, ``<container-id>-json.log``, and any rotated log files. After a container stops and Amazon ECS removes it, Amazon ECS deletes the container's directory. Read the log files before the container is removed.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   logDriverVolumeConfigurationProperty := &LogDriverVolumeConfigurationProperty{
//   	Driver: jsii.String("driver"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-daemontaskdefinition-logdrivervolumeconfiguration.html
//
type CfnDaemonTaskDefinitionPropsMixin_LogDriverVolumeConfigurationProperty struct {
	// The log driver whose log files the volume contains.
	//
	// The only supported value is ``json-file``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ecs-daemontaskdefinition-logdrivervolumeconfiguration.html#cfn-ecs-daemontaskdefinition-logdrivervolumeconfiguration-driver
	//
	Driver *string `field:"optional" json:"driver" yaml:"driver"`
}

