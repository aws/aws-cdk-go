package awsec2


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   multiAvailabilityZoneConfigurationProperty := &MultiAvailabilityZoneConfigurationProperty{
//   	ConfigurationType: jsii.String("configurationType"),
//   	ForceDetachStandby: jsii.Boolean(false),
//   	StandbyAvailabilityZones: &[]interface{}{
//   		&StandbyAvailabilityZoneProperty{
//   			AvailabilityZone: jsii.String("availabilityZone"),
//   			AvailabilityZoneId: jsii.String("availabilityZoneId"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-volume-multiavailabilityzoneconfiguration.html
//
type CfnVolumePropsMixin_MultiAvailabilityZoneConfigurationProperty struct {
	// The type of Multi-Availability Zone configuration for the volume.
	//
	// Valid values: multi-az-1. For this configuration, the volume is synchronously replicated to a standby replica in a second Availability Zone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-volume-multiavailabilityzoneconfiguration.html#cfn-ec2-volume-multiavailabilityzoneconfiguration-configurationtype
	//
	ConfigurationType *string `field:"optional" json:"configurationType" yaml:"configurationType"`
	// Specifies whether to force-detach the volume from any instance in the current standby Availability Zone as part of relocating the standby replica.
	//
	// Applies only when you change the standby Availability Zone of an existing volume. Before EBS can relocate the standby replica, the volume must be detached from the current standby Availability Zone. If the volume is attached and you do not set this property to true, the update fails. Setting it to true is highly recommended when the standby Availability Zone is unavailable, because a normal detach might not complete. This value is not returned when reading the volume and is ignored when creating a volume.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-volume-multiavailabilityzoneconfiguration.html#cfn-ec2-volume-multiavailabilityzoneconfiguration-forcedetachstandby
	//
	ForceDetachStandby interface{} `field:"optional" json:"forceDetachStandby" yaml:"forceDetachStandby"`
	// The standby Availability Zone for the Multi-Availability Zone volume.
	//
	// You must specify exactly one. To move the standby replica to a different Availability Zone, change this value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ec2-volume-multiavailabilityzoneconfiguration.html#cfn-ec2-volume-multiavailabilityzoneconfiguration-standbyavailabilityzones
	//
	StandbyAvailabilityZones interface{} `field:"optional" json:"standbyAvailabilityZones" yaml:"standbyAvailabilityZones"`
}

