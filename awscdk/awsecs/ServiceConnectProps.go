package awsecs


// Interface for Service Connect configuration.
//
// Example:
//   var cluster Cluster
//   var taskDefinition TaskDefinition
//   var containerOptions ContainerDefinitionOptions
//
//
//   container := taskDefinition.AddContainer(jsii.String("MyContainer"), containerOptions)
//
//   container.AddPortMappings(&PortMapping{
//   	Name: jsii.String("api"),
//   	ContainerPort: jsii.Number(8080),
//   })
//
//   cluster.AddDefaultCloudMapNamespace(&CloudMapNamespaceOptions{
//   	Name: jsii.String("local"),
//   })
//
//   service := ecs.NewFargateService(this, jsii.String("Service"), &FargateServiceProps{
//   	Cluster: Cluster,
//   	TaskDefinition: TaskDefinition,
//   	MinHealthyPercent: jsii.Number(100),
//   	ServiceConnectConfiguration: &ServiceConnectProps{
//   		Services: &[]ServiceConnectService{
//   			&ServiceConnectService{
//   				PortMappingName: jsii.String("api"),
//   				DnsName: jsii.String("http-api"),
//   				Port: jsii.Number(80),
//   			},
//   		},
//   	},
//   })
//
type ServiceConnectProps struct {
	// The configuration for Service Connect access logs.
	//
	// Access logs provide detailed telemetry about individual requests processed by the　Service Connect proxy.
	// Default: undefined - AWS ECS default is disabled, which means that access logs are not recorded.
	//
	AccessLogConfiguration *ServiceConnectAccessLogConfiguration `field:"optional" json:"accessLogConfiguration" yaml:"accessLogConfiguration"`
	// The log driver configuration to use for the Service Connect agent logs.
	// Default: - none.
	//
	LogDriver LogDriver `field:"optional" json:"logDriver" yaml:"logDriver"`
	// The cloudmap namespace to register this service into.
	// Default: the cloudmap namespace specified on the cluster.
	//
	Namespace *string `field:"optional" json:"namespace" yaml:"namespace"`
	// The list of Services, including a port mapping, terse client alias, and optional intermediate DNS name.
	//
	// This property may be left blank if the current ECS service does not need to advertise any ports via Service Connect.
	// Default: none.
	//
	Services *[]*ServiceConnectService `field:"optional" json:"services" yaml:"services"`
}

